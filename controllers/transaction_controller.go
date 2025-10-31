package controllers

import (
	"encoding/base64"
	"fmt"

	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

	"github.com/skip2/go-qrcode"
)

type TopUpRequest struct {
	Amount float64 `json:"amount"`
}

type ConfirmTopUpRequest struct {
	TransactionID uint `json:"transaction_id"`
}

type WithdrawRequest struct {
	Amount int64 `json:"amount"`
}

type TopUpResponse struct {
	Message       string `json:"message"`
	QRCode        string `json:"qr_code"`
	TransactionID uint   `json:"transaction_id"`
}

// ConfirmTopUpResponse for Swagger
type ConfirmTopUpResponse struct {
	Message string `json:"message"`
	Balance int64  `json:"balance"`
}

// WithdrawResponse for Swagger
type WithdrawResponse struct {
	Message string `json:"message"`
	Balance int64  `json:"balance"`
}

type ErrorResponse struct {
    Error   string `json:"error"`
    Message string `json:"message"`
}

type CancelTopUpRequest struct {
	TransactionID uint `json:"transaction_id"`
}

type CancelTopUpResponse struct {
	Message string `json:"message"`
}



// @Summary      Create Top-Up Transaction
// @Description  Generate a QR code for top-up
// @Tags         Wallet
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer Token"
// @Param        body body TopUpRequest true "Top-up amount"
// @Success      200 {object} TopUpResponse
// @Failure      400 {object} ErrorResponse
// @Router       /topup [post]
func CreateTopUp(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body TopUpRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Invalid request"})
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

		return c.JSON(TopUpResponse{
			Message:       "Scan this QR to complete top-up",
			QRCode:        qrBase64,
			TransactionID: txn.ID,
		})
	}
}

// @Summary      Confirm Top-Up
// @Description  Confirm a pending top-up transaction
// @Tags         Wallet
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer Token"
// @Param        body body ConfirmTopUpRequest true "Transaction ID"
// @Success      200 {object} ConfirmTopUpResponse
// @Failure      400 {object} ErrorResponse
// @Router       /topup/confirm [post]
func ConfirmTopUp(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body ConfirmTopUpRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Invalid request"})
		}

		txn := models.Transaction{}
		if err := db.First(&txn, body.TransactionID).Error; err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Transaction not found"})
		}

		if txn.Status != "pending" {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Transaction already completed"})
		}

		user := models.User{}
		db.First(&user, txn.UserID)
		user.Balance += txn.Amount
		db.Save(&user)

		txn.Status = "success"
		db.Save(&txn)

		return c.JSON(ConfirmTopUpResponse{
			Message: "Top-up completed",
			Balance: user.Balance,
		})
	}
}


// @Summary      Cancel Top-Up
// @Description  Cancel a pending top-up transaction
// @Tags         Wallet
// @Accept       json
// @Produce      json
// @Param        body body CancelTopUpRequest true "Transaction ID"
// @Success      200 {object} CancelTopUpResponse
// @Failure      400 {object} ErrorResponse
// @Router       /topup/cancel [post]
func CancelTopUp(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var body CancelTopUpRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Invalid request"})
		}

		txn := models.Transaction{}
		if err := db.First(&txn, body.TransactionID).Error; err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Transaction not found"})
		}

		if txn.Status != "pending" {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Cannot cancel non-pending transaction"})
		}

		if txn.Type != "topup" {
    		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Message: "Only top-up transactions can be cancelled"})
		}	


		txn.Status = "cancelled"
		if err := db.Save(&txn).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Message: "Failed to update transaction"})
		}

		return c.JSON(CancelTopUpResponse{
			Message: "Top-up cancelled successfully",
		})
	}
}


// @Summary      Withdraw
// @Description  Withdraw amount for drivers
// @Tags         Wallet
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer Token"
// @Param        body body WithdrawRequest true "Withdraw amount"
// @Success      200 {object} WithdrawResponse
// @Failure      400 {object} ErrorResponse
// @Failure      403 {object} ErrorResponse
// @Failure      404 {object} ErrorResponse
// @Router       /withdraw [post]
func Withdraw(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(404).JSON(ErrorResponse{Message: "User not found"})
		}

		if user.Role != models.RoleDriver {
			return c.Status(403).JSON(ErrorResponse{Message: "Only drivers can withdraw"})
		}

		var body WithdrawRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(400).JSON(ErrorResponse{Message: "Invalid input"})
		}

		if user.Balance < body.Amount {
			return c.Status(400).JSON(ErrorResponse{Message: "Insufficient balance"})
		}

		user.Balance -= body.Amount
		db.Save(&user)

		tx := models.Transaction{UserID: user.ID, Amount: body.Amount, Type: models.Withdraw, Status: "success"}
		db.Create(&tx)

		return c.JSON(WithdrawResponse{
			Message: "Withdraw success",
			Balance: user.Balance,
		})
	}
}

// @Summary      Get Transaction History
// @Description  Retrieve user's top-up and withdraw history
// @Tags         Wallet
// @Accept       json
// @Produce      json
// @Success      200 {array} models.TransactionSwagger "List of transactions"
// @Failure      401 {object} ErrorResponse
// @Router       /transactions/history [get]
func GetTransactionHistory(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var transactions []models.Transaction
		if err := db.
			Where("user_id = ?", userID).
			Order("created_at desc").
			Find(&transactions).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Message: "Failed to retrieve transaction history",
			})
		}

		history := make([]models.TransactionSwagger, len(transactions))
		for i, tx := range transactions {
			history[i] = models.TransactionSwagger{
				ID:        tx.ID,
				UserID:    tx.UserID,
				Amount:    tx.Amount,
				Type:      string(tx.Type),
				Status:    tx.Status,
				CreatedAt: tx.CreatedAt,
			}
		}

		return c.JSON(history)
	}
}


