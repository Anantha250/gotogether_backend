package Controller

import (
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"Softdev_Backend/models"
)

func GetAllReports(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var reports []models.Report
		if err := db.Find(&reports).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(reports)
	}
}

func ResolveReport(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		var report models.Report
		if err := db.First(&report, id).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
		}
		report.Status = "resolved"
		db.Save(&report)
		return c.JSON(report)
	}
}

func BanUser(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		var user models.User
		if err := db.First(&user, id).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}
		user.IsBanned = true
		db.Save(&user)
		return c.JSON(fiber.Map{"message": "User banned"})
	}
}

func UnbanUser(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Params("id")
		var user models.User
		if err := db.First(&user, id).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}
		user.IsBanned = false
		db.Save(&user)
		return c.JSON(fiber.Map{"message": "User unbanned"})
	}
}
