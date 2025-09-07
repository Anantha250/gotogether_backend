package Controller

import (
	"Softdev_Backend/models"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func PayToEscrow(db *gorm.DB) fiber.Handler {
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


		err := db.Transaction(func(tx *gorm.DB) error {

			user.Balance -= body.Amount
			if err := tx.Save(&user).Error; err != nil {
				return err
			}


			var escrow models.Escrow
			if err := tx.First(&escrow).Error; err != nil {
				escrow.Balance = 0
				if err := tx.Create(&escrow).Error; err != nil {
					return err
				}
			}
			escrow.Balance += float64(body.Amount)
			if err := tx.Save(&escrow).Error; err != nil {
				return err
			}

			trx := models.Transaction{
				UserID: user.ID,
				Amount: body.Amount,
				Type:   "pay_to_escrow",
				Status: "success",
			}
			if err := tx.Create(&trx).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to pay to escrow"})
		}

		return c.JSON(fiber.Map{
			"message": "Payment to escrow success",
			"user":    user,
		})
	}
}

func ReleaseToDriver(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        tripID := c.Params("id")

        var trip models.Trip
        if err := db.First(&trip, tripID).Error; err != nil {
            return c.Status(404).JSON(fiber.Map{"error": "Trip not found"})
        }

        if trip.Status != "completed" {
            return c.Status(400).JSON(fiber.Map{"error": "Trip not completed yet"})
        }

        var driver models.User
        if err := db.First(&driver, trip.DriverID).Error; err != nil {
            return c.Status(404).JSON(fiber.Map{"error": "Driver not found"})
        }

        if driver.Role != "driver" {
            return c.Status(400).JSON(fiber.Map{"error": "This user is not a driver"})
        }

        // หักค่าธรรมเนียม 20%
		payout := float64(trip.Amount) * 0.8

		driver.Balance += int64(payout)
		if err := db.Save(&driver).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to update driver balance"})
		}

        tx := models.Transaction{
            UserID: driver.ID,
			Amount: int64(payout),
			Type:   "payout",
            Status: "success",
        }
        db.Create(&tx)

        return c.JSON(fiber.Map{
            "message": "Payment released to driver",
            "driver_id": driver.ID,
            "payout": payout,
            "balance": driver.Balance,
        })
    }
}


