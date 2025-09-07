package Controller

import (
	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"

)

func CompleteTrip(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        tripID := c.Params("id")
        userID := c.Locals("user_id").(uint)

        var trip models.Trip
        if err := db.Preload("Driver").Preload("Passenger").First(&trip, tripID).Error; err != nil {
            return c.Status(404).JSON(fiber.Map{"error": "Trip not found"})
        }

        if trip.PassengerID != userID {
            return c.Status(403).JSON(fiber.Map{"error": "Not authorized"})
        }

        if trip.Status != "ongoing" {
            return c.Status(400).JSON(fiber.Map{"error": "Trip already completed or canceled"})
        }

        var escrow models.Escrow
        if err := db.First(&escrow).Error; err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "Escrow not found"})
        }

        fee := int64(float64(trip.Amount) * 0.2)       // 20% platform fee
        driverAmount := trip.Amount - float64(fee)

        if escrow.Balance < trip.Amount {
            return c.Status(400).JSON(fiber.Map{"error": "Escrow balance insufficient"})
        }

        // 6. จ่ายเงิน
        escrow.Balance -= trip.Amount
        db.Save(&escrow)

        var driver models.User
        if err := db.First(&driver, trip.DriverID).Error; err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "Driver not found"})
        }
        driver.Balance += int64(driverAmount)
        db.Save(&driver)

        // 7. อัปเดต trip status
        trip.Status = "completed"
        db.Save(&trip)

        // 8. สร้าง transaction ประวัติ
        tx := models.Transaction{
            UserID: trip.PassengerID,
            Amount: int64(trip.Amount),
            Type:   "trip_payment",
            Status: "success",
        }
        db.Create(&tx)

        return c.JSON(fiber.Map{
            "message":        "Trip completed and driver paid",
            "driver_amount":  driverAmount,
            "platform_fee":   fee,
            "trip_status":    trip.Status,
        })
    }
}
