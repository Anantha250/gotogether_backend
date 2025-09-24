package Controller

import (
	"Softdev_Backend/models"
	"errors"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AcceptHistoricalRequest struct {
	VehicleID uint `json:"vehicle_id" validate:"required"`
}


func AcceptActiveEmergencyRequest(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		emergencyReqID, _ := c.ParamsInt("id")
        currentTripID, _ := c.ParamsInt("trip_id")

		db.Transaction(func(tx *gorm.DB) error {
			var req models.EmergencyTripRequest
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&req, emergencyReqID).Error; err != nil {
				return errors.New("emergency request not found")
			}
			if req.Status != "searching_active" {
				return errors.New("this emergency request is no longer active")
			}

			var currentTrip models.Trip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&currentTrip, currentTripID).Error; err != nil {
				return errors.New("current trip not found")
			}
			if currentTrip.DriverID != driverUserID {
				return errors.New("unauthorized: this is not your current trip")
			}

			if currentTrip.Capacity < req.Seats {
				return errors.New("not enough capacity on the current trip")
			}
			currentTrip.Capacity -= req.Seats

			newReservation := models.Reservation{
				TripID:            currentTrip.ID,
				PassengerID:       req.PassengerID,
				Status:            "confirmed",
				Amount:            req.Amount,
				EscrowStatus:      "pending",
				Seats:             req.Seats,
				DropoffLocationID: 0,
			}

			req.Status = "matched"
			req.MatchedDriverID = &driverUserID
			req.MatchedTripID = &currentTrip.ID
			
			if err := tx.Save(&currentTrip).Error; err != nil { return err }
			if err := tx.Create(&newReservation).Error; err != nil { return err }
			if err := tx.Save(&req).Error; err != nil { return err }

			return nil
		})
		return c.JSON(fiber.Map{"message": "Emergency passenger added to your trip!"})
	}
}

func AcceptHistoricalEmergencyRequest(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		emergencyReqID, _ := c.ParamsInt("id")

		var acceptReq AcceptHistoricalRequest
		if err := c.BodyParser(&acceptReq); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
		}

		if err := db.Transaction(func(tx *gorm.DB) error {
			var req models.EmergencyTripRequest

			if err := tx.First(&req, emergencyReqID).Error; err != nil {
				return errors.New("emergency request not found")
			}

			var selectedVehicle models.DriverVehicle

			if err := tx.Where("driver_id = ?", driverUserID).First(&selectedVehicle, acceptReq.VehicleID).Error; err != nil {
				return errors.New("vehicle not found or does not belong to you")
			}
			if req.Status != "searching_historical" {
				return errors.New("this emergency request is no longer available for historical matching")
			}
			
			newPath := models.Path{ /* ... */ }
			tx.Create(&newPath)

			newTrip := models.Trip{
				DriverID: driverUserID,
				PathID: newPath.ID,
				CarType: selectedVehicle.VehicleType,
				Capacity: selectedVehicle.Seats - req.Seats,
				Status: "booked",
			}
			tx.Create(&newTrip)

			newReservation := models.Reservation{
				TripID: newTrip.ID,
				PassengerID: req.PassengerID,
				// ...
			}
			tx.Create(&newReservation)

			req.Status = "matched"
			req.MatchedDriverID = &driverUserID
			req.MatchedTripID = &newTrip.ID
			tx.Save(&req)
			
			return nil
		}); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"message": "Emergency trip created successfully!"})
	}
}