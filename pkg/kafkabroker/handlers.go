package kafkabroker

import (
	"encoding/json"

	"fmt"
)

// Payload structs for registration events
type RegistrationConfirmedData struct {
	RegistrationID string `json:"registration_id"`
	EventID        string `json:"event_id"`
	UserID         string `json:"user_id"`
	Gender         string `json:"gender"`
	Timestamp      string `json:"timestamp"`
}

type RegistrationCancelledData struct {
	RegistrationID string `json:"registration_id"`
	EventID        string `json:"event_id"`
	UserID         string `json:"user_id"`
	Reason         string `json:"reason"`
	Gender         string `json:"gender"`
	Timestamp      string `json:"timestamp"`
}

type eventService interface {
	UpdateRegistrationConfirmed(id, gender string) error
	UpdateRegistrationCancelled(id, gender string) error
}

// KafkaHandler delegates to event service
type KafkaHandler struct {
	eventSvc eventService
}

func NewKafkaHandler(svc eventService) *KafkaHandler {
	return &KafkaHandler{eventSvc: svc}
}

func (h *KafkaHandler) HandleRegistrationConfirmed(raw json.RawMessage) error {
	var d RegistrationConfirmedData
	if err := json.Unmarshal(raw, &d); err != nil {
		return fmt.Errorf("invalid confirmed payload: %w", err)
	}

	gender := d.Gender
	if gender == "" {
		gender = "male"
	}

	return h.eventSvc.UpdateRegistrationConfirmed(d.EventID, gender)
}

func (h *KafkaHandler) HandleRegistrationCancelled(raw json.RawMessage) error {
	var d RegistrationCancelledData
	if err := json.Unmarshal(raw, &d); err != nil {
		return fmt.Errorf("invalid cancelled payload: %w", err)
	}

	gender := d.Gender
	if gender == "" {
		gender = "male"
	}
	return h.eventSvc.UpdateRegistrationCancelled(d.EventID, gender)
}
