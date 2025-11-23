package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type EventCategory struct {
	CategoryID  string         `gorm:"type:char(36);primaryKey"`
	Name        string         `gorm:"type:varchar(100);unique;not null"`
	Description string         `gorm:"type:text"`
	CreatedAt   time.Time      `gorm:"type:timestamp;autoCreateTime"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

func (c *EventCategory) BeforeCreate(tx *gorm.DB) (err error) {
	c.CategoryID = uuid.New().String()

	return nil
}
