package database

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQClient manages a thread-safe TCP connection with automatic socket recovery.
type RabbitMQClient struct {
	url  string
	Conn *amqp.Connection
	mu   sync.RWMutex
}

func NewRabbitMQClient(url string) (*RabbitMQClient, error) {
	client := &RabbitMQClient{url: url}
	if err := client.connect(); err != nil {
		return nil, err
	}
	log.Println("[RabbitMQ] Connection initialized")
	return client, nil
}

func (r *RabbitMQClient) connect() error {
	conn, err := amqp.DialConfig(r.url, amqp.Config{
		Heartbeat: 10 * time.Second,
	})
	if err != nil {
		return err
	}
	r.Conn = conn
	return nil
}

func (r *RabbitMQClient) ensureConnection() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.Conn == nil || r.Conn.IsClosed() {
		log.Println("[RabbitMQ] Re-establishing closed TCP connection...")
		if err := r.connect(); err != nil {
			return err
		}
		log.Println("[RabbitMQ] Reconnected successfully")
	}
	return nil
}

func (r *RabbitMQClient) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Conn != nil && !r.Conn.IsClosed() {
		_ = r.Conn.Close()
	}
	log.Println("[RabbitMQ] Connection closed")
}

// RabbitMQChannel wraps an AMQP channel with publisher confirms and mandatory return detection.
type RabbitMQChannel struct {
	ch            *amqp.Channel
	publishMu     sync.Mutex
	confirmations <-chan amqp.Confirmation
	returns       <-chan amqp.Return
}

func (r *RabbitMQClient) NewChannel() (*RabbitMQChannel, error) {
	if err := r.ensureConnection(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	ch, err := r.Conn.Channel()
	r.mu.RUnlock()

	if err != nil {
		return nil, err
	}
	if err := ch.Confirm(false); err != nil {
		_ = ch.Close()
		return nil, fmt.Errorf("enable rabbitmq publisher confirms: %w", err)
	}
	confirmations := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	returns := ch.NotifyReturn(make(chan amqp.Return, 1))
	return &RabbitMQChannel{
		ch:            ch,
		confirmations: confirmations,
		returns:       returns,
	}, nil
}

func (rc *RabbitMQChannel) Close() {
	if rc == nil {
		return
	}
	rc.publishMu.Lock()
	defer rc.publishMu.Unlock()
	if rc.ch != nil {
		_ = rc.ch.Close()
		rc.ch = nil
	}
}

func (rc *RabbitMQChannel) discardLocked() {
	if rc.ch != nil {
		_ = rc.ch.Close()
		rc.ch = nil
	}
}

func (rc *RabbitMQChannel) Publish(ctx context.Context, queueName string, payload []byte) error {
	return rc.publishConfirmed(ctx, queueName, nil, payload)
}

func (rc *RabbitMQChannel) PublishWithHeaders(ctx context.Context, queueName string, headers amqp.Table, body []byte) error {
	return rc.publishConfirmed(ctx, queueName, headers, body)
}

func (rc *RabbitMQChannel) publishConfirmed(ctx context.Context, queueName string, headers amqp.Table, body []byte) error {
	if rc == nil {
		return errors.New("rabbitmq channel is nil")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if queueName == "" {
		return errors.New("rabbitmq queue name is empty")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	rc.publishMu.Lock()
	defer rc.publishMu.Unlock()

	if rc.ch == nil || rc.ch.IsClosed() {
		return errors.New("rabbitmq channel is closed")
	}
	if _, err := rc.ch.QueueDeclarePassive(queueName, true, false, false, false, nil); err != nil {
		rc.discardLocked()
		return fmt.Errorf("queue %q unavailable: %w", queueName, err)
	}

	if err := rc.ch.PublishWithContext(ctx, "", queueName, true, false, amqp.Publishing{
		Headers:      headers,
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
	}); err != nil {
		rc.discardLocked()
		return fmt.Errorf("publish to queue %q failed: %w", queueName, err)
	}

	select {
	case confirmation, ok := <-rc.confirmations:
		if !ok {
			rc.discardLocked()
			return errors.New("rabbitmq publisher confirmation channel closed")
		}
		if !confirmation.Ack {
			rc.discardLocked()
			return fmt.Errorf("rabbitmq broker NACK publish to queue %q (delivery tag %d)", queueName, confirmation.DeliveryTag)
		}
		select {
		case returned, ok := <-rc.returns:
			if ok {
				rc.discardLocked()
				return fmt.Errorf("rabbitmq returned unroutable message for queue %q: %s", queueName, returned.ReplyText)
			}
		default:
		}
		return nil
	case <-ctx.Done():
		rc.discardLocked()
		return ctx.Err()
	}
}

func (rc *RabbitMQChannel) DeclareQueueWithDLQ(mainQueue string) error {
	dlqName := mainQueue + "_dlq"

	_, err := rc.ch.QueueDeclare(dlqName, true, false, false, false, nil)
	if err != nil {
		return err
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": dlqName,
	}
	_, err = rc.ch.QueueDeclare(mainQueue, true, false, false, false, args)
	return err
}

func (rc *RabbitMQChannel) ConsumeWithoutDeclare(queueName string) (<-chan amqp.Delivery, error) {
	return rc.ch.Consume(queueName, "", false, false, false, false, nil)
}

func (rc *RabbitMQChannel) Consume(queueName string) (<-chan amqp.Delivery, error) {
	_, err := rc.ch.QueueDeclare(queueName, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	return rc.ch.Consume(queueName, "", false, false, false, false, nil)
}
