package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventSchedule struct {
	ScheduleID  string         `gorm:"type:char(36);primaryKey;unique"`
	EventID     string         `gorm:"type:char(36);not null;index"`
	Title       string         `gorm:"type:varchar(255);not null"`
	Description string         `gorm:"type:text"`
	Speaker     string         `gorm:"type:varchar(255)"`
	StartTime   time.Time      `gorm:"type:timestamp;not null"`
	EndTime     time.Time      `gorm:"type:timestamp;not null"`
	Location    string         `gorm:"type:varchar(255)"`
	CreatedAt   time.Time      `gorm:"type:timestamp;autoCreateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`

	//Event Event `gorm:"foreignKey:EventID;references:EventID"`
}

func (s *EventSchedule) BeforeCreate(tx *gorm.DB) (err error) {

	s.ScheduleID = uuid.New().String()

	return nil
}
