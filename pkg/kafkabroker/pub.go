package kafkabroker

import (
	"context"
	"encoding/json"
	"event_service/pkg/entities"
	"time"

	"github.com/segmentio/kafka-go"
)

type KafkaPublisher struct {
	writer *kafka.Writer
}

func NewKafkaPublisher(brokers []string, topic string) *KafkaPublisher {
	return &KafkaPublisher{
		writer: kafka.NewWriter(kafka.WriterConfig{
			Brokers: brokers,
			Topic:   topic,
		}),
	}
}

func (p *KafkaPublisher) publish(eventName string, payload interface{}) error {
	msgBytes, err := json.Marshal(map[string]interface{}{
		"event": eventName,
		"data":  payload,
	})
	if err != nil {
		return err
	}

	return p.writer.WriteMessages(
		context.Background(),
		kafka.Message{
			Key:   []byte(eventName),
			Value: msgBytes,
		},
	)
}

type PayloadEventCreated struct {
	EventID   string  `json:"event_id"`
	Title     string  `json:"title"`
	EventType string  `json:"event_type"`
	StartDate string  `json:"StartDate"`
	Price     float64 `json:"price"`
	CreatedBy string  `json:"created_by"`
	Timestamp string  `json:"timestamp"`
}

func (p *KafkaPublisher) PublishEventCreated(e *entities.Event) error {
	payload := PayloadEventCreated{
		EventID:   e.EventID,
		Title:     e.Title,
		EventType: e.EventType,
		StartDate: e.StartDate.String(),
		Price:     e.Price,
		CreatedBy: e.CreatedBy,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return p.publish("event.created", payload)
}

type PayloadEventUpdated struct {
	EventID       string   `json:"event_id"`
	UpdatedFields []string `json:"updated_fields"`
	Timestamp     string   `json:"timestamp"`
}

func (p *KafkaPublisher) PublishEventUpdated(e *entities.Event) error {
	payload := PayloadEventUpdated{
		EventID:       e.EventID,
		UpdatedFields: []string{"title", "description"},
		Timestamp:     time.Now().Format(time.RFC3339),
	}

	return p.publish("event.updated", payload)
}

type PayloadEventStatusChanged struct {
	EventID   string `json:"event_id"`
	OldStatus string `json:"old_status"`
	NewStatus string `json:"new_status"`
	Timestamp string `json:"timestamp"`
}

func (p *KafkaPublisher) PublishEventStatusChanged(eventID, oldStatus, newStatus string) error {
	payload := PayloadEventStatusChanged{
		EventID:   eventID,
		OldStatus: oldStatus,
		NewStatus: newStatus,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return p.publish("event.status.changed", payload)
}

type PayloadEventQoutaUpdated struct {
	EventID    string `json:"event_id"`
	Gender     string `json:"gender"`
	Registered int    `json:"registered"`
	Quota      int    `json:"quota"`
	Timestamp  string `json:"timestamp"`
}

func (p *KafkaPublisher) PublishEventQuotaUpdated(eventID, gender string, registered, qouta int) error {
	payload := PayloadEventQoutaUpdated{
		EventID:    eventID,
		Gender:     gender,
		Registered: registered,
		Quota:      qouta,
		Timestamp:  time.Now().Format(time.RFC3339),
	}

	return p.publish("event.quota.updated", payload)
}
