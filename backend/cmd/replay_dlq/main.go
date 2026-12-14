package main

import (
	"context"
	"log"
	"time"

	"simrs-backend/internal/config"

	"github.com/joho/godotenv"
	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	_ = godotenv.Load()
	cfg := config.LoadConfig()

	conn, err := amqp.Dial(cfg.RabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ (%s): %v", cfg.RabbitURL, err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open AMQP channel: %v", err)
	}
	defer ch.Close()

	dlqName := "satusehat_anc_v2_dlq"
	mainQueue := "satusehat_anc_v2"

	log.Printf("[DLQ REPLAYER] Replaying dead-letter messages from %s -> %s", dlqName, mainQueue)

	msgs, err := ch.Consume(
		dlqName,
		"dlq_replayer",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to consume from DLQ: %v", err)
	}

	count := 0
	timeout := time.After(3 * time.Second)

Loop:
	for {
		select {
		case d := <-msgs:
			if d.Body == nil {
				continue
			}

			// Strip prior retry headers so replayed messages receive a fresh retry budget.
			err = ch.PublishWithContext(context.Background(),
				"",
				mainQueue,
				false,
				false,
				amqp.Publishing{
					ContentType:  "application/json",
					Body:         d.Body,
					DeliveryMode: amqp.Persistent,
					Headers:      nil,
				},
			)

			if err != nil {
				log.Printf("Failed to replay message: %v", err)
				_ = d.Nack(false, true)
			} else {
				count++
				_ = d.Ack(false)
			}

			timeout = time.After(3 * time.Second)

		case <-timeout:
			log.Println("DLQ drained.")
			break Loop
		}
	}

	log.Printf("Completed. Replayed %d messages back to primary queue.", count)
}
