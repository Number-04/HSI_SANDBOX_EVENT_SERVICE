package main

import (
	"event_service/api/adapter"
	"event_service/api/routes"
	"event_service/config"
	"event_service/pkg/event"
	"event_service/pkg/kafkabroker"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	db := config.ConnectDB()
	cfg := config.LoadConfig()

	// KAFKA
	brokers := []string{"localhost:9092"}
	eventTopic := "event.events"
	registrationTopic := "registration.events"
	groupID := "group_event"

	publisher := kafkabroker.NewKafkaPublisher(brokers, eventTopic)

	// JWT
	jwtGenerator := adapter.NewJWTGenerator([]byte(cfg.JWT_SECRET_KEY))

	// REPO
	eventRepository := event.NewEventRepository(db)

	// SERVICE
	eventService := event.NewEventService(eventRepository, publisher, jwtGenerator)

	// HANDLER KAFKA
	kafkaHandler := kafkabroker.NewKafkaHandler(eventService)

	// SUBSCRIBER
	subscriber := kafkabroker.NewKafkaSubscriber(brokers, registrationTopic, groupID, kafkaHandler)
	go subscriber.Start()
	defer subscriber.Close()

	// FIBER
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowCredentials: false,
	}))

	routes.EventRoute(app, eventService)

	app.Listen(cfg.APP_PORT)
}
