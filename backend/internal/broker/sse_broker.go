package broker

import (
	"encoding/json"
	"log"
	"sync"
)

type SSEMessagePayload struct {
	Action string          `json:"action"`
	Data   json.RawMessage `json:"data"`
}

type SSEBroker interface {
	Subscribe() chan string
	Unsubscribe(ch chan string)
	Broadcast(action string, dataJSON []byte)
}

type sseBrokerImpl struct {
	subscribers sync.Map
}

func NewSSEBroker() SSEBroker {
	return &sseBrokerImpl{}
}

func (b *sseBrokerImpl) Subscribe() chan string {
	ch := make(chan string, 10)
	b.subscribers.Store(ch, true)
	return ch
}

func (b *sseBrokerImpl) Unsubscribe(ch chan string) {
	_, exists := b.subscribers.LoadAndDelete(ch)
	if exists {
		close(ch)
	}
}

func (b *sseBrokerImpl) Broadcast(action string, dataJSON []byte) {
	payload := SSEMessagePayload{
		Action: action,
		Data:   json.RawMessage(dataJSON),
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[SSE Broker] Failed to marshal JSON payload: %v", err)
		return
	}

	messageStr := string(jsonBytes)

	b.subscribers.Range(func(key, value any) bool {
		ch, ok := key.(chan string)
		if !ok {
			return true
		}

		select {
		case ch <- messageStr:
		default:
			log.Println("[SSE Broker] Subscriber buffer full, dropping broadcast message")
		}

		return true
	})
}
