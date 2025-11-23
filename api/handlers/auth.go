package handlers

import (
	"event_service/pkg/event"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
)

func JWTprotected(service *event.EventService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		if authHeader == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Authorization Token is required",
			})
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		tokenStr = strings.TrimSpace(tokenStr)

		rawClaims, err := service.ValidateToken(tokenStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"type":    "error",
				"message": "Invalid or expired Token",
			})
		}

		// convert ke MapClaims
		claims := rawClaims.(jwt.MapClaims)

		// simpan claims
		c.Locals("claims", claims)

		// simpan user_id
		c.Locals("user_id", claims["user_id"])

		fmt.Println("CLAIMS:", claims)

		return c.Next()
	}
}
