package handlers

import (
	"errors"
	"event_service/api/adapter"
	"event_service/pkg/entities"
	"event_service/pkg/event"
	helpers "event_service/pkg/utils/helper"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ResClaims struct {
	UserID   string    `json:"user_id"`
	Name     string    `json:"name"`
	Username string    `json:"username"`
	Role     string    `json:"role"`
	Exp      time.Time `json:"exp"`
}

type ReqCreateEvent struct {
	Title              string  `json:"title" binding:"required"`
	Description        string  `json:"description"`
	EventType          string  `json:"event_type" binding:"required,oneof=seminar daurah"`
	StartDate          string  `json:"start_date" binding:"required"`
	EndDate            string  `json:"end_date" binding:"required"`
	Location           string  `json:"location" binding:"required"`
	LocationDetail     string  `json:"location_detail"`
	LocationMapURL     string  `json:"location_map_url"`
	QuotaMale          int     `json:"quota_male" binding:"required,gte=0"`
	QuotaFemale        int     `json:"quota_female" binding:"required,gte=0"`
	RegisteredMale     int     `json:"registered_male"`
	RegisteredFemale   int     `json:"registered_female"`
	RegistrationStart  string  `json:"registration_start" binding:"required"`
	RegistrationEnd    string  `json:"registration_end" binding:"required"`
	Price              float64 `json:"price" binding:"gte=0"`
	Currency           string  `json:"currency" binding:"omitempty,len=3"`
	Status             string  `json:"status" binding:"omitempty,oneof=draft open closed ongoing completed cancelled"`
	TermsAndConditions string  `json:"terms_and_conditions"`
}

func CreateEvent(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(string)

		var req ReqCreateEvent

		err := c.BodyParser(&req)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to create event",
				"error":   err.Error(),
			})
		}

		startDate, err := helpers.ParseDateAutoRegion(req.StartDate)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to create event",
				"error":   err.Error(),
			})
		}

		endDate, err := helpers.ParseDateAutoRegion(req.EndDate)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to create event",
				"error":   err.Error(),
			})
		}

		registrationStart, err := helpers.ParseDateAutoRegion(req.RegistrationStart)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to create event",
				"error":   err.Error(),
			})
		}

		registrationEnd, err := helpers.ParseDateAutoRegion(req.RegistrationEnd)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to create event",
				"error":   err.Error(),
			})
		}

		newEvent := entities.Event{
			Title:              req.Title,
			Description:        req.Description,
			EventType:          req.EventType,
			StartDate:          startDate,
			EndDate:            endDate,
			Location:           req.Location,
			LocationDetail:     req.LocationDetail,
			LocationMapURL:     req.LocationMapURL,
			QuotaMale:          req.QuotaMale,
			QuotaFemale:        req.QuotaFemale,
			RegisteredMale:     req.RegisteredMale,
			RegisteredFemale:   req.RegisteredFemale,
			RegistrationStart:  registrationStart,
			RegistrationEnd:    registrationEnd,
			Price:              req.Price,
			Currency:           req.Currency,
			Status:             req.Status,
			TermsAndConditions: req.TermsAndConditions,
			CreatedBy:          userID,
		}

		ev, err := s.CreateEvent(newEvent)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to create eventss",
				"error":   err.Error(),
			})
		}

		res := ResEvent{
			EventID:            ev.EventID,
			Title:              ev.Title,
			Description:        ev.Description,
			EventType:          ev.EventType,
			StartDate:          ev.StartDate,
			EndDate:            ev.EndDate,
			Location:           ev.Location,
			LocationDetail:     ev.LocationDetail,
			LocationMapURL:     ev.LocationMapURL,
			QuotaMale:          ev.QuotaMale,
			QuotaFemale:        ev.QuotaFemale,
			RegisteredMale:     ev.RegisteredMale,
			RegisteredFemale:   ev.RegisteredFemale,
			RegistrationStart:  ev.RegistrationStart,
			RegistrationEnd:    ev.RegistrationEnd,
			Price:              ev.Price,
			Currency:           ev.Currency,
			Status:             ev.Status,
			TermsAndConditions: ev.TermsAndConditions,
			CreatedBy:          ev.CreatedBy,
			CreatedAt:          ev.CreatedAt,
			UpdatedAt:          ev.UpdatedAt,
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Created Event has been successfull",
			"data":    res,
		})
	}
}

type ResEvent struct {
	EventID            string    `json:"event_id"`
	Title              string    `json:"title"`
	Description        string    `json:"description"`
	EventType          string    `json:"event_type"`
	StartDate          time.Time `json:"start_date"`
	EndDate            time.Time `json:"end_date"`
	Location           string    `json:"location"`
	LocationDetail     string    `json:"location_detail"`
	LocationMapURL     string    `json:"location_map_url"`
	QuotaMale          int       `json:"quota_male"`
	QuotaFemale        int       `json:"quota_female"`
	RegisteredMale     int       `json:"registered_male"`
	RegisteredFemale   int       `json:"registered_female"`
	RegistrationStart  time.Time `json:"registration_start"`
	RegistrationEnd    time.Time `json:"registration_end"`
	Price              float64   `json:"price"`
	Currency           string    `json:"currency"`
	Status             string    `json:"status"`
	TermsAndConditions string    `json:"terms_and_conditions"`
	CreatedBy          string    `json:"created_by"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func ListEvents(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		title := c.Query("title")
		eventType := c.Query("event_type")
		location := c.Query("location")
		status := c.Query("status")

		filter := adapter.FilterListEvents{
			Title:     title,
			EventType: eventType,
			Location:  location,
			Status:    status,
		}

		list, err := s.ListEvents(filter)

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to get list events",
			})
		}

		var events []ResEvent

		for _, v := range list {
			events = append(events, ResEvent{
				EventID:            v.EventID,
				Title:              v.Title,
				Description:        v.Description,
				EventType:          v.EventType,
				StartDate:          v.StartDate,
				EndDate:            v.EndDate,
				Location:           v.Location,
				LocationDetail:     v.LocationDetail,
				LocationMapURL:     v.LocationMapURL,
				QuotaMale:          v.QuotaMale,
				QuotaFemale:        v.QuotaFemale,
				RegisteredMale:     v.RegisteredMale,
				RegisteredFemale:   v.RegisteredFemale,
				RegistrationStart:  v.RegistrationStart,
				RegistrationEnd:    v.RegistrationEnd,
				Price:              v.Price,
				Currency:           v.Currency,
				Status:             v.Status,
				TermsAndConditions: v.TermsAndConditions,
				CreatedBy:          v.CreatedBy,
				CreatedAt:          v.CreatedAt,
				UpdatedAt:          v.UpdatedAt,
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "List Events",
			"data":    events,
		})
	}
}

func GetEventByID(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")

		event, err := s.GetEventByID(eventID)
		if err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"type":    "error",
					"message": "Event not found",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to get event",
			})
		}

		res := ResEvent{
			EventID:            event.EventID,
			Title:              event.Title,
			Description:        event.Description,
			EventType:          event.EventType,
			StartDate:          event.StartDate,
			EndDate:            event.EndDate,
			Location:           event.Location,
			LocationDetail:     event.LocationDetail,
			LocationMapURL:     event.LocationMapURL,
			QuotaMale:          event.QuotaMale,
			QuotaFemale:        event.QuotaFemale,
			RegisteredMale:     event.RegisteredMale,
			RegisteredFemale:   event.RegisteredFemale,
			RegistrationStart:  event.RegistrationStart,
			RegistrationEnd:    event.RegistrationEnd,
			Price:              event.Price,
			Currency:           event.Currency,
			Status:             event.Status,
			TermsAndConditions: event.TermsAndConditions,
			CreatedBy:          event.CreatedBy,
			CreatedAt:          event.CreatedAt,
			UpdatedAt:          event.UpdatedAt,
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Get event success",
			"data":    res,
		})
	}
}

func UpdateEvent(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")

		var req ReqCreateEvent

		err := c.BodyParser(&req)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
			})
		}

		_, err = s.GetEventByID(eventID)
		if err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"type":    "error",
					"message": "Event not found",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
			})
		}

		startDate, err := helpers.ParseDateAutoRegion(req.StartDate)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
				"error":   err.Error(),
			})
		}

		endDate, err := helpers.ParseDateAutoRegion(req.EndDate)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
				"error":   err.Error(),
			})
		}

		registrationStart, err := helpers.ParseDateAutoRegion(req.RegistrationStart)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
				"error":   err.Error(),
			})
		}

		registrationEnd, err := helpers.ParseDateAutoRegion(req.RegistrationEnd)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
				"error":   err.Error(),
			})
		}

		newEvent := entities.Event{
			Title:              req.Title,
			Description:        req.Description,
			EventType:          req.EventType,
			StartDate:          startDate,
			EndDate:            endDate,
			Location:           req.Location,
			LocationDetail:     req.LocationDetail,
			LocationMapURL:     req.LocationMapURL,
			QuotaMale:          req.QuotaMale,
			QuotaFemale:        req.QuotaFemale,
			RegistrationStart:  registrationStart,
			RegistrationEnd:    registrationEnd,
			Price:              req.Price,
			Currency:           req.Currency,
			Status:             req.Status,
			TermsAndConditions: req.TermsAndConditions,
		}

		event, err := s.UpdateEvent(newEvent, eventID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Updated Event has been failed",
			})
		}

		res := ResEvent{
			EventID:            eventID,
			Title:              event.Title,
			Description:        event.Description,
			EventType:          event.EventType,
			StartDate:          event.StartDate,
			EndDate:            event.EndDate,
			Location:           event.Location,
			LocationDetail:     event.LocationDetail,
			LocationMapURL:     event.LocationMapURL,
			QuotaMale:          event.QuotaMale,
			QuotaFemale:        event.QuotaFemale,
			RegisteredMale:     event.RegisteredMale,
			RegisteredFemale:   event.RegisteredFemale,
			RegistrationStart:  event.RegistrationStart,
			RegistrationEnd:    event.RegistrationEnd,
			Price:              event.Price,
			Currency:           event.Currency,
			Status:             event.Status,
			TermsAndConditions: event.TermsAndConditions,
			CreatedAt:          event.CreatedAt,
			UpdatedAt:          event.UpdatedAt,
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Event has been updated",
			"data":    res,
		})
	}
}

func DeleteEvent(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")

		_, err := s.GetEventByID(eventID)
		if err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"type":    "error",
					"message": "Event not found",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to delete event",
			})
		}

		err = s.DeleteEvent(eventID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to delete event",
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Event has been deleted",
		})
	}
}

/*
- draft → open (manual by admin)
- open → **closed** (auto when registration_end passed)
  - *registration_end : 11 November 2025 11:00 PM*
  - *ketika pendaftar membuka pada 12 November 2025 1:00 AM (pendaftaran sudah tutup)*

- closed→ **ongoing** (auto when start_date reached)
- ongoing → **completed** (manual or auto when end_date passed)
*/

type ReqUpdateEventStatus struct {
	Status string `json:"status"`
}

func UpdateEventStatus(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")
		now := time.Now()

		var req ReqUpdateEventStatus
		err := c.BodyParser(&req)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
			})
		}

		status := req.Status

		event, err := s.GetEventByID(eventID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"type":    "error",
					"message": "Event not found",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event status",
			})
		}

		newStatus := event.Status

		//OTOMATIS
		if now.After(event.RegistrationEnd) && event.Status == "open" {
			newStatus = "closed"
		} else if now.After(event.StartDate) && event.Status == "closed" {
			newStatus = "ongoing"
		} else if now.After(event.EndDate) && event.Status == "ongoing" {
			newStatus = "completed"
		}

		//MANUAL
		if status != "" {
			newStatus = status
		}

		//JIKA TIDAK ASA PERUBAHAN STATUS
		if newStatus == event.Status {
			return c.JSON(fiber.Map{
				"type":    "success",
				"message": "No status change",
				"data": fiber.Map{
					"event_id": eventID,
					"status":   newStatus,
				},
			})

		}

		oldStatus := event.Status
		err = s.UpdateEventStatus(eventID, oldStatus, newStatus)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event status",
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Event status has been updated",
			"data": fiber.Map{
				"event_id": eventID,
				"status":   newStatus,
			},
		})
	}
}

func GetEventStatistics(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")

		_, err := s.GetEventByID(eventID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"type":    "error",
					"message": "Event not found",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to get event statistics",
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Get event statistics",
			"data":    0,
		})
	}
}

type ResEventQuota struct {
	EventID    string `json:"event_id"`
	Gender     string `json:"gender"`
	Qouta      int    `json:"qouta"`
	Registered int    `json:"registered"`
}

func GetEventQouta(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")
		gender := c.Query("gender")

		if gender == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to get qouta event",
			})
		}

		event, err := s.GetEventByID(eventID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"type":    "error",
					"message": "Event not found",
				})
			}

			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to get qouta event",
			})
		}

		var res ResEventQuota

		switch gender {
		case "male":
			res = ResEventQuota{
				EventID:    eventID,
				Gender:     gender,
				Qouta:      event.QuotaMale,
				Registered: event.RegisteredMale,
			}
		case "female":
			res = ResEventQuota{
				EventID:    eventID,
				Gender:     gender,
				Qouta:      event.QuotaFemale,
				Registered: event.RegisteredFemale,
			}
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Get quota event",
			"data":    res,
		})
	}
}

type ReqUpdateEventQuota struct {
	Gender string `json:"gender" binding:"required,oneof=male female"`
	Quota  int    `json:"qouta" binding:"required"`
}

func UpdateEventQouta(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")

		var req ReqUpdateEventQuota
		err := c.BodyParser(&req)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to update event",
			})
		}

		_, err = s.GetEventByID(eventID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Event not found",
			})
		}

		var res ResEventQuota

		switch req.Gender {
		case "male":
			event, err := s.UpdateQuotaEventMale(eventID, req.Quota)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"type":    "error",
					"message": "Failed to update quota event",
				})
			}

			res = ResEventQuota{
				EventID: eventID,
				Gender:  "male",
				Qouta:   event.QuotaMale,
			}

		case "female":
			event, err := s.UpdateQuotaEventFemale(eventID, req.Quota)
			if err != nil {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"type":    "error",
					"message": "Failed to update quota event",
				})
			}

			res = ResEventQuota{
				EventID: eventID,
				Gender:  "female",
				Qouta:   event.QuotaFemale,
			}

		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Gender must be male or female",
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Event quota has been updated",
			"data":    res,
		})
	}
}

func SearchEvents(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		search := c.Query("search")

		events, err := s.SearchEvents(search)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Failed to search events",
			})
		}

		var res []ResEvent

		for _, e := range events {
			res = append(res, ResEvent{
				EventID:            e.EventID,
				Title:              e.Title,
				Description:        e.Description,
				EventType:          e.EventType,
				StartDate:          e.StartDate,
				EndDate:            e.EndDate,
				Location:           e.Location,
				LocationDetail:     e.LocationDetail,
				LocationMapURL:     e.LocationMapURL,
				QuotaMale:          e.QuotaMale,
				QuotaFemale:        e.QuotaFemale,
				RegisteredMale:     e.RegisteredMale,
				RegisteredFemale:   e.RegisteredFemale,
				RegistrationStart:  e.RegistrationStart,
				RegistrationEnd:    e.RegistrationEnd,
				Price:              e.Price,
				Currency:           e.Currency,
				Status:             e.Status,
				TermsAndConditions: e.TermsAndConditions,
				CreatedAt:          e.CreatedAt,
				UpdatedAt:          e.UpdatedAt,
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Search event with keyword '" + search + "'",
			"data":    res,
		})
	}
}

func GetListOfRegistrants(s *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		eventID := c.Params("id")

		_, err := s.GetEventByID(eventID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"type":    "error",
				"message": "Event not found",
			})
		}

		return c.JSON(fiber.Map{
			"type":    "success",
			"message": "Get List of registrants",
			"data":    0,
		})
	}
}
