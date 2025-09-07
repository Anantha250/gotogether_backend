package Controller

import (
	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/skip2/go-qrcode"
    "encoding/base64"
	"fmt"
)

func CreateTopUp(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        type Request struct {
            Amount float64 `json:"amount"`
        }
        var body Request
        if err := c.BodyParser(&body); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
        }

        userID := c.Locals("user_id").(uint)

        txn := models.Transaction{
            UserID: userID,
			Amount: int64(body.Amount),
            Type:   "topup",
            Status: "pending",
        }
        db.Create(&txn)

        qrData := fmt.Sprintf("topup://txn/%d", txn.ID)
        png, _ := qrcode.Encode(qrData, qrcode.Medium, 256)
        qrBase64 := base64.StdEncoding.EncodeToString(png)

        return c.JSON(fiber.Map{
            "message": "Scan this QR to complete top-up",
            "qr_code": qrBase64, // frontend สามารถ render เป็น <img src="data:image/png;base64,...."/>
            "transaction_id": txn.ID,
        })
    }
}

func ConfirmTopUp(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        type Request struct {
            TransactionID uint `json:"transaction_id"`
        }
        var body Request
        if err := c.BodyParser(&body); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
        }

        txn := models.Transaction{}
        if err := db.First(&txn, body.TransactionID).Error; err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Transaction not found"})
        }

        if txn.Status != "pending" {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Transaction already completed"})
        }

        user := models.User{}
        db.First(&user, txn.UserID)
        user.Balance += txn.Amount
        db.Save(&user)

        txn.Status = "success"
        db.Save(&txn)

        return c.JSON(fiber.Map{
            "message": "Top-up completed",
            "balance": user.Balance,
        })
    }
}

// func Pay(db *gorm.DB) fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		userID := c.Locals("user_id").(uint)

// 		var body struct {
// 			Amount int64 `json:"amount"`
// 		}
// 		if err := c.BodyParser(&body); err != nil {
// 			return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
// 		}

// 		var user models.User
// 		if err := db.First(&user, userID).Error; err != nil {
// 			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
// 		}

// 		if user.Balance < body.Amount {
// 			return c.Status(400).JSON(fiber.Map{"error": "Insufficient balance"})
// 		}

// 		user.Balance -= body.Amount
// 		db.Save(&user)

// 		tx := models.Transaction{UserID: user.ID, Amount: body.Amount, Type: models.Payment, Status: "success"}
// 		db.Create(&tx)

// 		return c.JSON(fiber.Map{"message": "Payment success", "balance": user.Balance})
// 	}
// }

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
