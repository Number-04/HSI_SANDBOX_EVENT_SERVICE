package entities

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Event struct {
	EventID            string         `gorm:"type:char(36);primaryKey;unique"`
	Title              string         `gorm:"type:varchar(255);not null"`
	Description        string         `gorm:"type:text"`
	EventType          string         `gorm:"type:enum('seminar','daurah');not null"`
	StartDate          time.Time      `gorm:"type:timestamp;index:idx_events_dates;not null"`
	EndDate            time.Time      `gorm:"type:timestamp;index:idx_events_dates;not null"`
	Location           string         `gorm:"type:varchar(500);not null"`
	LocationDetail     string         `gorm:"type:text"`
	LocationMapURL     string         `gorm:"type:varchar(500)"`
	QuotaMale          int            `gorm:"not null;default:0"`
	QuotaFemale        int            `gorm:"not null;default:0"`
	RegisteredMale     int            `gorm:"not null;default:0"`
	RegisteredFemale   int            `gorm:"not null;default:0"`
	RegistrationStart  time.Time      `gorm:"type:timestamp;index:idx_events_registration_period;not null"`
	RegistrationEnd    time.Time      `gorm:"type:timestamp;index:idx_events_registration_period;not null"`
	Price              float64        `gorm:"type:decimal(10,2);default:0"`
	Currency           string         `gorm:"type:varchar(3);default:'IDR'"`
	Status             string         `gorm:"type:enum('draft','open','closed','ongoing','completed','cancelled');index:idx_events_status;default:'draft'"`
	TermsAndConditions string         `gorm:"type:text"`
	CreatedBy          string         `gorm:"type:char(36);not null"`
	CreatedAt          time.Time      `gorm:"type:timestamp;autoCreateTime"`
	UpdatedAt          time.Time      `gorm:"type:timestamp;autoUpdateTime"`
	DeletedAt          gorm.DeletedAt `gorm:"type:timestamp;"`

	EventSchedules []EventSchedule `gorm:"foreignKey:EventID;references:EventID;constraint:OnDelete:CASCADE;"`
}

func (e *Event) BeforeCreate(tx *gorm.DB) (err error) {
	if e.EventID == "" {
		e.EventID = uuid.New().String()
	}
	return nil
}

func (e *Event) BeforeSave(tx *gorm.DB) (err error) {
	return e.Validate()
}

func (e *Event) Validate() error {
	if e.EndDate.Before(e.StartDate) {
		return errors.New("end_date harus lebih besar dari start_date")
	}
	if e.RegistrationEnd.Before(e.RegistrationStart) {
		return errors.New("registration_end harus >= registration_start")
	}
	if e.RegisteredMale > e.QuotaMale {
		return errors.New("registered_male tidak boleh melebihi quota_male")
	}
	if e.RegisteredFemale > e.QuotaFemale {
		return errors.New("registered_female tidak boleh melebihi quota_female")
	}
	return nil
}
