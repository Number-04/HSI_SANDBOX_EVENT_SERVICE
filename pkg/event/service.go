package event

import (
	"event_service/api/adapter"
	"event_service/pkg/entities"

	"github.com/golang-jwt/jwt/v4"
)

type EventRepository interface {
	CreateEvent(event entities.Event) (entities.Event, error)
	ListEvents(filter adapter.FilterListEvents) ([]entities.Event, error)
	GetEventByID(id string) (entities.Event, error)
	UpdateEvent(event entities.Event, id string) (entities.Event, error)
	DeleteEvent(id string) error

	UpdateEventStatus(id string, status string) error
	GetQuotaEventMale(id string) (int, error)
	UpdateQuotaEventMale(id string, quotaMale int) (entities.Event, error)
	SearchEvents(query string) ([]entities.Event, error)
	GetQuotaEventFemale(id string) (int, error)
	UpdateQuotaEventFemale(id string, quotaFemale int) (entities.Event, error)

	UpdateRegistrationConfirmed(id, gender string) error
	UpdateRegistrationCancelled(id, gender string) error
}

type KafkaPublisher interface {
	PublishEventCreated(e *entities.Event) error
	PublishEventUpdated(e *entities.Event) error
	PublishEventStatusChanged(eventID, oldStatus, newStatus string) error
	PublishEventQuotaUpdated(eventID, gender string, registered, quota int) error
}

type TokenGenerator interface {
	ValidateToken(token string) (jwt.Claims, error)
}

type EventService struct {
	repo      EventRepository
	pub       KafkaPublisher
	generator TokenGenerator
}

func NewEventService(repo EventRepository, pub KafkaPublisher, generator TokenGenerator) *EventService {
	return &EventService{repo: repo, pub: pub, generator: generator}
}

func (s *EventService) ValidateToken(token string) (jwt.Claims, error) {
	claims, err := s.generator.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	return claims, nil
}

func (s *EventService) CreateEvent(event entities.Event) (entities.Event, error) {
	//Kafka event created
	newEvent, err := s.repo.CreateEvent(event)

	if err == nil {
		s.pub.PublishEventCreated(&newEvent)
	}

	return newEvent, err
}

func (s *EventService) ListEvents(filter adapter.FilterListEvents) ([]entities.Event, error) {
	return s.repo.ListEvents(filter)
}

func (s *EventService) GetEventByID(id string) (entities.Event, error) {
	return s.repo.GetEventByID(id)
}

func (s *EventService) UpdateEvent(event entities.Event, id string) (entities.Event, error) {
	newEvent, err := s.repo.UpdateEvent(event, id)

	if err == nil {
		s.pub.PublishEventUpdated(&newEvent)
	}

	return newEvent, err
}

func (s *EventService) DeleteEvent(id string) error {
	return s.repo.DeleteEvent(id)
}

func (s *EventService) UpdateEventStatus(id, oldStatus, newStatus string) error {
	err := s.repo.UpdateEventStatus(id, newStatus)

	if err == nil {
		s.pub.PublishEventStatusChanged(id, oldStatus, newStatus)
	}

	return err
}

func (s *EventService) GetQuotaEventMale(id string) (int, error) {
	return s.repo.GetQuotaEventMale(id)
}

func (s *EventService) UpdateQuotaEventMale(id string, quotaMale int) (entities.Event, error) {
	event, err := s.repo.UpdateQuotaEventMale(id, quotaMale)

	if err == nil {
		s.pub.PublishEventQuotaUpdated(id, "male", event.RegisteredMale, event.QuotaMale)
	}

	return event, err

}

func (s *EventService) SearchEvents(query string) ([]entities.Event, error) {
	return s.repo.SearchEvents(query)
}

func (s *EventService) GetQuotaEventFemale(id string) (int, error) {
	return s.repo.GetQuotaEventFemale(id)
}

func (s *EventService) UpdateQuotaEventFemale(id string, quotaFemale int) (entities.Event, error) {
	event, err := s.repo.UpdateQuotaEventFemale(id, quotaFemale)

	if err == nil {
		s.pub.PublishEventQuotaUpdated(id, "female", event.RegisteredFemale, event.QuotaFemale)
	}

	return event, err
}

func (s *EventService) UpdateRegistrationConfirmed(id, gender string) error {
	return s.repo.UpdateRegistrationConfirmed(id, gender)
}

func (s *EventService) UpdateRegistrationCancelled(id, gender string) error {
	return s.repo.UpdateRegistrationCancelled(id, gender)
}
