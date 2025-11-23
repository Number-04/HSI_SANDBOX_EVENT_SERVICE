package kafkabroker

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
)

type KafkaSubscriber struct {
	reader  *kafka.Reader
	handler *KafkaHandler
}

func NewKafkaSubscriber(brokers []string, topic, groupID string, handler *KafkaHandler) *KafkaSubscriber {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		GroupID: groupID,
		Topic:   topic,
	})

	return &KafkaSubscriber{
		reader:  reader,
		handler: handler,
	}
}

func (kc *KafkaSubscriber) Start() {
	fmt.Println("[Kafka Consumer] Listening...")

	for {
		msg, err := kc.reader.ReadMessage(context.Background())
		if err != nil {
			fmt.Printf("[Kafka Consumer] gagal membaca message: %v\n", err)
			continue
		}

		fmt.Printf("[Kafka Consumer] key=%s value=%s\n", string(msg.Key), string(msg.Value))

		switch string(msg.Key) {
		case "registration.confirmed":
			if err := kc.handler.HandleRegistrationConfirmed(msg.Value); err != nil {
				fmt.Println("[Kafka Consumer] error handling confirmed:", err)
			}

		case "registration.cancelled":
			if err := kc.handler.HandleRegistrationCancelled(msg.Value); err != nil {
				fmt.Println("[Kafka Consumer] error handling cancelled:", err)
			}

		default:
			fmt.Println("[Kafka Consumer] Unknown key:", string(msg.Key))
		}
	}
}

func (kc *KafkaSubscriber) Close() error {
	return kc.reader.Close()
}
