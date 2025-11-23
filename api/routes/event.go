package routes

import (
	"event_service/api/handlers"
	"event_service/pkg/event"

	"github.com/gofiber/fiber/v2"
)

func EventRoute(api fiber.Router, s *event.EventService) {
	v1 := api.Group("api/v1/events")

	v1.Use(handlers.JWTprotected(s))

	v1.Post("/", handlers.CreateEvent(s))
	v1.Get("/", handlers.ListEvents(s))
	v1.Get("/search", handlers.SearchEvents(s))

	v1.Get("/:id", handlers.GetEventByID(s))
	v1.Put("/:id", handlers.UpdateEvent(s))
	v1.Delete("/:id", handlers.DeleteEvent(s))

	v1.Patch("/:id/status", handlers.UpdateEventStatus(s))
	v1.Get("/:id/statistics", handlers.GetEventStatistics(s))
	v1.Get("/:id/quota", handlers.GetEventQouta(s))
	v1.Patch("/:id/quota", handlers.UpdateEventQouta(s))
	v1.Get("/:id/registrants", handlers.GetListOfRegistrants(s))
}
