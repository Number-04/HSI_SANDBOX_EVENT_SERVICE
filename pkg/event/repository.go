package event

import (
	"event_service/api/adapter"
	"event_service/pkg/entities"

	"gorm.io/gorm"
)

type eventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *eventRepository {
	return &eventRepository{db: db}
}

func (r *eventRepository) CreateEvent(event entities.Event) (entities.Event, error) {
	err := r.db.Create(&event).Error

	return event, err

}

func (r *eventRepository) ListEvents(filter adapter.FilterListEvents) ([]entities.Event, error) {
	var events []entities.Event
	db := r.db

	if filter.Title != "" {
		db = db.Where("title LIKE ?", "%"+filter.Title+"%")
	}

	if filter.EventType != "" {
		db = db.Where("event_type = ?", filter.EventType)
	}

	if filter.Location != "" {
		db = db.Where("location LIKE ?", "%"+filter.Location+"%")
	}

	if filter.Status != "" {
		db = db.Where("status = ?", filter.Status)
	}

	err := db.Find(&events).Error
	return events, err
}

func (r *eventRepository) GetEventByID(id string) (entities.Event, error) {
	var event entities.Event
	err := r.db.Where("event_id = ?", id).First(&event).Error
	return event, err
}

func (r *eventRepository) UpdateEvent(event entities.Event, id string) (entities.Event, error) {
	err := r.db.Model(&entities.Event{}).
		Where("event_id = ?", id).
		Updates(&event).Error

	if err != nil {
		return entities.Event{}, err
	}

	var ev entities.Event

	err = r.db.Where("event_id = ?", id).Find(&ev).Error

	return ev, err
}

func (r *eventRepository) DeleteEvent(id string) error {
	return r.db.Where("event_id = ?", id).Delete(&entities.Event{}).Error
}

func (r *eventRepository) UpdateEventStatus(id string, status string) error {
	return r.db.Model(&entities.Event{}).Where("event_id = ?", id).Update("status", status).Error
}

func (r *eventRepository) GetQuotaEventMale(id string) (int, error) {
	var event entities.Event
	err := r.db.Where("event_id = ?", id).Select("quota_male").First(&event).Error
	return event.QuotaMale, err
}

func (r *eventRepository) UpdateQuotaEventMale(id string, quotaMale int) (entities.Event, error) {
	var event entities.Event

	err := r.db.Model(&entities.Event{}).
		Where("event_id = ?", id).
		Update("quota_male", quotaMale).
		Error

	if err != nil {
		return event, err
	}

	err = r.db.Where("event_id = ?", id).First(&event).Error
	if err != nil {
		return event, err
	}

	return event, nil
}

func (r *eventRepository) GetQuotaEventFemale(id string) (int, error) {
	var event entities.Event
	err := r.db.Select("quota_female").First(&event, id).Error
	return event.QuotaFemale, err
}

func (r *eventRepository) UpdateQuotaEventFemale(id string, quotaFemale int) (entities.Event, error) {
	var event entities.Event

	err := r.db.Model(&entities.Event{}).
		Where("event_id = ?", id).
		Update("quota_female", quotaFemale).
		Error

	if err != nil {
		return event, err
	}

	err = r.db.Where("event_id = ?", id).First(&event).Error
	if err != nil {
		return event, err
	}

	return event, nil
}

func (r *eventRepository) SearchEvents(query string) ([]entities.Event, error) {
	var events []entities.Event
	err := r.db.Where("title LIKE ?", "%"+query+"%").Find(&events).Error
	return events, err
}

func (r *eventRepository) GetListOfRegistrantsMale(id string) (int, error) {
	var event entities.Event
	err := r.db.Select("registered_male").First(&event, id).Error
	return event.RegisteredMale, err
}

func (r *eventRepository) GetListOfRegistrantsFemale(id string) (int, error) {
	var event entities.Event
	err := r.db.Select("registered_female").First(&event, id).Error
	return event.RegisteredFemale, err
}

func (r *eventRepository) UpdateRegistrationConfirmed(id, gender string) error {
	var event entities.Event
	err := r.db.Where("event_id = ?", id).First(&event).Error
	if err != nil {
		return err
	}

	if gender == "male" {
		event.RegisteredMale += 1
	}

	if gender == "female" {
		event.RegisteredFemale += 1
	}

	err = r.db.Save(&event).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *eventRepository) UpdateRegistrationCancelled(id, gender string) error {
	var event entities.Event
	err := r.db.Where("event_id = ?", id).First(&event).Error
	if err != nil {
		return err
	}

	if gender == "male" {
		if event.RegisteredMale != 0 {
			event.RegisteredMale -= 1
		}
	}

	if gender == "female" {
		if event.RegisteredFemale != 0 {
			event.RegisteredFemale -= 1
		}
	}

	err = r.db.Save(&event).Error
	if err != nil {
		return err
	}

	return nil
}
