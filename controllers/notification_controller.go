package controllers

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/services"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetNotifications godoc
// @Summary      Get my notifications
// @Description  Retrieves all notifications belonging to the authenticated user.
// @Tags         Notifications
// @Produce      json
// @Success      200 {array} dto.NotificationResponse
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      500 {object} map[string]string "Failed to fetch notifications"
// @Router       /notifications/my [get]
func GetNotifications(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		var notifications []dto.NotificationResponse
		if err := db.Table("notifications").
			Select("id, user_id, trip_id, title, type").
			Where("user_id = ?", userID).
			Scan(&notifications).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch notifications"})
		}
		return c.JSON(notifications)
	}
}

// CreateNotification creates a new notification for a user (for testing purposes)
func CreateNotification(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		type Request struct {
			Title         string `json:"title"`
			Type          string `json:"type"`
			ReservationID uint   `json:"reservation_id,omitempty"`
		}
		userID := c.Locals("user_id").(uint)
		var req Request
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request " + err.Error()})
		}

		notification := services.CreateNotification(userID, req.Title, req.Type, &req.ReservationID)
		if err := services.SaveNotification(db, notification); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create notification"})
		}

		return c.Status(fiber.StatusCreated).JSON(notification)
	}
}
