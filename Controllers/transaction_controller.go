package Controller

import (
	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func TopUp(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var body struct {
			Amount int64 `json:"amount"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
		}

		if body.Amount <= 0 {
			return c.Status(400).JSON(fiber.Map{"error": "Amount must be > 0"})
		}

		// อัปเดต balance
		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}
		user.Balance += body.Amount
		db.Save(&user)

		// สร้าง transaction
		tx := models.Transaction{UserID: user.ID, Amount: body.Amount, Type: models.TopUp, Status: "success"}
		db.Create(&tx)

		return c.JSON(fiber.Map{"message": "Top up success", "balance": user.Balance})
	}
}

func Pay(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var body struct {
			Amount int64 `json:"amount"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
		}

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}

		if user.Balance < body.Amount {
			return c.Status(400).JSON(fiber.Map{"error": "Insufficient balance"})
		}

		user.Balance -= body.Amount
		db.Save(&user)

		tx := models.Transaction{UserID: user.ID, Amount: body.Amount, Type: models.Payment, Status: "success"}
		db.Create(&tx)

		return c.JSON(fiber.Map{"message": "Payment success", "balance": user.Balance})
	}
}

func Withdraw(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}

		if user.Role != models.RoleDriver {
			return c.Status(403).JSON(fiber.Map{"error": "Only drivers can withdraw"})
		}

		var body struct {
			Amount int64 `json:"amount"`
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
		}

		if user.Balance < body.Amount {
			return c.Status(400).JSON(fiber.Map{"error": "Insufficient balance"})
		}

		user.Balance -= body.Amount
		db.Save(&user)

		tx := models.Transaction{UserID: user.ID, Amount: body.Amount, Type: models.Withdraw, Status: "success"}
		db.Create(&tx)

		return c.JSON(fiber.Map{"message": "Withdraw success", "balance": user.Balance})
	}
}
