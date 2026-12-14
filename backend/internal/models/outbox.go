package models

import (
	"time"

	"github.com/google/uuid"
)

type OutboxEvent struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	QueueName string    `gorm:"type:varchar(100);not null;index" json:"queue_name"`
	Payload   string    `gorm:"type:jsonb;not null" json:"payload"`
	Status    string    `gorm:"type:varchar(20);default:'pending';index;index:idx_outbox_status_created,priority:1" json:"status"`
	CreatedAt time.Time `gorm:"not null;index;index:idx_outbox_status_created,priority:2" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null" json:"updated_at"`
	Error     string    `gorm:"type:text" json:"error,omitempty"`
}
