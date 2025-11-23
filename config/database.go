package config

import (
	"event_service/pkg/entities"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func ConnectDB() *gorm.DB {

	DB_HOSTNAME := LoadConfig().DB_HOSTNAME
	DB_PORT := LoadConfig().DB_PORT
	DB_USERNAME := LoadConfig().DB_USERNAME
	DB_PASSWORD := LoadConfig().DB_PASSWORD
	DB_NAME := LoadConfig().DB_NAME

	dsn := DB_USERNAME + ":" + DB_PASSWORD + "@tcp(" + DB_HOSTNAME + ":" + DB_PORT + ")/" + DB_NAME + "?charset=utf8mb4&parseTime=True&loc=Local"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal konek DB:", err)
	}

	db.AutoMigrate(
		&entities.Event{},
		&entities.EventSchedule{},
		&entities.EventCategory{},
		&entities.EventCategoryMapping{},
	)

	fmt.Println("✅ Database connected & migrated")
	return db
}
