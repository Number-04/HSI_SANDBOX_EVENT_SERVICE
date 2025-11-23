package entities

type EventCategoryMapping struct {
	EventID    string `gorm:"type:char(36);not null;primaryKey"`
	CategoryID string `gorm:"type:char(36);not null;primaryKey"`

	Event    Event         `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE;"`
	Category EventCategory `gorm:"foreignKey:CategoryID;constraint:OnDelete:CASCADE;"`
}
