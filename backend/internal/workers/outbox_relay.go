package workers

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"simrs-backend/internal/database"
	"simrs-backend/internal/models"
	"simrs-backend/internal/utils"
)

const (
	outboxBatchSize    = 100
	outboxPollInterval = time.Second
	outboxRetryDelay   = 5 * time.Second
	outboxLeaseTimeout = 5 * time.Minute
)

type outboxStatusUpdate struct {
	Status    string    `gorm:"column:status"`
	Error     string    `gorm:"column:error"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

// StartOutboxRelay polls pending transactional outbox rows using SKIP LOCKED,
// reclaims stale processing leases, and publishes to RabbitMQ with publisher confirms.
func StartOutboxRelay(ctx context.Context, db *gorm.DB, rmqClient *database.RabbitMQClient) {
	if ctx == nil || db == nil || rmqClient == nil {
		log.Println("[OUTBOX RELAY] Context, database, and RabbitMQ client are required")
		return
	}

	var rmqCh *database.RabbitMQChannel
	openChannel := func() error {
		newChannel, err := rmqClient.NewChannel()
		if err != nil {
			return err
		}
		if rmqCh != nil {
			rmqCh.Close()
		}
		rmqCh = newChannel
		return nil
	}
	closeChannel := func() {
		if rmqCh != nil {
			rmqCh.Close()
			rmqCh = nil
		}
	}
	defer closeChannel()

	for rmqCh == nil {
		if err := openChannel(); err == nil {
			break
		} else {
			log.Printf("[OUTBOX RELAY] Failed to open RabbitMQ channel: %v", err)
		}
		if !waitForOutboxRelayContext(ctx, 3*time.Second) {
			return
		}
	}

	log.Println("[OUTBOX RELAY] Worker started with publisher confirms and lease recovery")
	ticker := time.NewTicker(outboxPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[OUTBOX RELAY] Shutdown signal received")
			return
		case <-ticker.C:
		}

		if rmqCh == nil {
			if err := openChannel(); err != nil {
				log.Printf("[OUTBOX RELAY] Reconnect failed: %v", err)
				continue
			}
		}

		now := utils.NowUTC()
		retryBefore := now.Add(-outboxRetryDelay)
		staleProcessingBefore := now.Add(-outboxLeaseTimeout)
		events := make([]models.OutboxEvent, 0, outboxBatchSize)
		errClaim := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Session(&gorm.Session{NewDB: true}).
				Set("system_operation", true).
				Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where(
					"status = ? OR (status = ? AND updated_at <= ?) OR (status = ? AND updated_at <= ?)",
					"pending", "failed_retry", retryBefore, "processing", staleProcessingBefore,
				).
				Order("created_at ASC").
				Limit(outboxBatchSize).
				Find(&events).Error; err != nil {
				return err
			}
			if len(events) == 0 {
				return nil
			}

			ids := make([]uuid.UUID, 0, len(events))
			for _, event := range events {
				ids = append(ids, event.ID)
			}
			result := tx.Session(&gorm.Session{NewDB: true}).
				Set("system_operation", true).
				Model(&models.OutboxEvent{}).
				Where("id IN ?", ids).
				Updates(map[string]interface{}{
					"status":     "processing",
					"updated_at": now,
					"error":      "",
				})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != int64(len(ids)) {
				return fmt.Errorf("incomplete outbox claim: claimed %d of %d events", result.RowsAffected, len(ids))
			}
			return nil
		})
		if errClaim != nil {
			if ctx.Err() == nil {
				log.Printf("[OUTBOX RELAY] Failed to claim events: %v", errClaim)
			}
			continue
		}
		if len(events) == 0 {
			continue
		}

		successfulIDs := make([]uuid.UUID, 0, len(events))
		failedMap := make(map[uuid.UUID]string)

		for i, event := range events {
			if err := ctx.Err(); err != nil {
				for _, pending := range events[i:] {
					failedMap[pending.ID] = "publish cancelled during shutdown: " + err.Error()
				}
				break
			}

			if rmqCh == nil {
				failedMap[event.ID] = "RabbitMQ channel unavailable after prior publish failure"
				for _, pending := range events[i+1:] {
					failedMap[pending.ID] = failedMap[event.ID]
				}
				break
			}

			publishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			err := rmqCh.PublishWithHeaders(publishCtx, event.QueueName, amqp.Table{
				"x-event-id": event.ID.String(),
			}, []byte(event.Payload))
			cancel()

			if err != nil {
				failedMap[event.ID] = err.Error()
				closeChannel()
				for _, pending := range events[i+1:] {
					failedMap[pending.ID] = "publish skipped because RabbitMQ channel failed: " + err.Error()
				}
				break
			}
			successfulIDs = append(successfulIDs, event.ID)
		}

		if len(successfulIDs) > 0 {
			result := db.WithContext(ctx).Session(&gorm.Session{NewDB: true}).
				Set("system_operation", true).
				Model(&models.OutboxEvent{}).
				Where("id IN ? AND status = ?", successfulIDs, "processing").
				Select("Status", "Error", "UpdatedAt").
				Updates(&outboxStatusUpdate{Status: "sent", Error: "", UpdatedAt: utils.NowUTC()})
			if result.Error != nil {
				log.Printf("[OUTBOX RELAY] Publish succeeded, but updating status to sent failed: %v", result.Error)
			} else if result.RowsAffected != int64(len(successfulIDs)) {
				log.Printf("[OUTBOX RELAY] Sent status updated for %d of %d events", result.RowsAffected, len(successfulIDs))
			}
		}

		for id, message := range failedMap {
			result := db.WithContext(ctx).Session(&gorm.Session{NewDB: true}).
				Set("system_operation", true).
				Model(&models.OutboxEvent{}).
				Where("id = ? AND status = ?", id, "processing").
				Select("Status", "Error", "UpdatedAt").
				Updates(&outboxStatusUpdate{Status: "failed_retry", Error: message, UpdatedAt: utils.NowUTC()})
			if result.Error != nil {
				log.Printf("[OUTBOX RELAY] Failed to mark event %s as failed_retry: %v", id, result.Error)
			}
		}
	}
}

func waitForOutboxRelayContext(ctx context.Context, duration time.Duration) bool {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
