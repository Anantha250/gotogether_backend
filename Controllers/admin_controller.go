package Controller

import (
	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetAllReports ดึงรายงานทั้งหมดสำหรับ admin
func GetAllReports(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// แปลง user_id ปลอดภัย
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized", "userID": userID})
		}

		user := &models.User{}
		if err := db.First(user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if user.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		var reports []models.Report
		if err := db.Find(&reports).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(reports)
	}
}

// ResolveReport เปลี่ยนสถานะ report เป็น resolved
func ResolveReport(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		adminUser := &models.User{}
		if err := db.First(adminUser, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if adminUser.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		reportID := c.Params("id")
		report := &models.Report{}
		if err := db.First(report, reportID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		report.Status = "resolved"
		db.Save(report)
		return c.JSON(report)
	}
}

// BanUser แบนผู้ใช้งาน
func BanUser(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		adminUser := &models.User{}
		if err := db.First(adminUser, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if adminUser.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		targetID := c.Params("id")
		user := &models.User{}
		if err := db.First(user, targetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		user.IsBanned = true
		db.Save(user)
		return c.JSON(fiber.Map{"message": "User banned"})
	}
}

// UnbanUser ปลดแบนผู้ใช้งาน
func UnbanUser(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		adminUser := &models.User{}
		if err := db.First(adminUser, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if adminUser.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		targetID := c.Params("id")
		user := &models.User{}
		if err := db.First(user, targetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		user.IsBanned = false
		db.Save(user)
		return c.JSON(fiber.Map{"message": "User unbanned"})
	}
}
