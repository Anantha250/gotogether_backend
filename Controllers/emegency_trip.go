package controllers

import (
	"Softdev_Backend/models"
	"errors"
	"fmt"
	"math"
	"time"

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

		var createdReservation models.Reservation
		err := db.Transaction(func(tx *gorm.DB) error {
			var req models.EmergencyTripRequest
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&req, emergencyReqID).Error; err != nil {
				return errors.New("emergency request not found")
			}
			if req.Status != "searching_active" {
				return errors.New("this emergency request is no longer active")
			}

			var currentTrip models.Trip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Path.Locations").First(&currentTrip, currentTripID).Error; err != nil {
				return errors.New("current trip not found")
			}
			if currentTrip.DriverID != driverUserID {
				return errors.New("unauthorized: this is not your current trip")
			}
			if currentTrip.Capacity < req.Seats {
				return errors.New("not enough capacity on the current trip")
			}

			var dropoffLocationID uint
			var foundDropoff = false
			minDistance := math.MaxFloat64
			for _, loc := range currentTrip.Path.Locations {
				distance := Haversine(req.DestLat, req.DestLng, loc.Lat, loc.Lng)
				if distance < minDistance {
					minDistance = distance
					dropoffLocationID = loc.ID
				}
			}
			if minDistance <= 0.5 { 
				foundDropoff = true
			}
			if !foundDropoff {
				return errors.New("passenger destination is not on the current trip's path")
			}

			var passenger models.User
			if err := tx.First(&passenger, req.PassengerID).Error; err != nil {
				return errors.New("passenger not found")
			}
			if float64(passenger.Balance) < req.Amount {
				return errors.New("passenger has insufficient balance for this emergency trip")
			}
			passenger.Balance -= int64(req.Amount)
			if err := tx.Save(&passenger).Error; err != nil {
				return errors.New("failed to deduct passenger balance")
			}

			currentTrip.Capacity -= req.Seats

			newReservation := models.Reservation{
				TripID:            currentTrip.ID,
				PassengerID:       req.PassengerID,
				Status:            "confirmed",
				Amount:            req.Amount,
				EscrowStatus:      "pending",
				Seats:             req.Seats,
				DropoffLocationID: dropoffLocationID,
			}

			req.Status = "matched"
			req.MatchedDriverID = &driverUserID
			req.MatchedTripID = &currentTrip.ID
			
			if err := tx.Save(&currentTrip).Error; err != nil { return err }
			if err := tx.Create(&newReservation).Error; err != nil { return err }
			if err := tx.Save(&req).Error; err != nil { return err }
			
			createdReservation = newReservation
			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		
		// TODO: ส่ง Notification แจ้งผู้โดยสารว่าเจอรถแล้ว
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Emergency passenger added to your trip!",
			"reservation": createdReservation,
		})
	}
}

func AcceptHistoricalEmergencyRequest(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		emergencyReqID, _ := c.ParamsInt("id")
		
		var acceptReq AcceptHistoricalRequest

		var newTripData models.Trip
		err := db.Transaction(func(tx *gorm.DB) error {
			var req models.EmergencyTripRequest
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&req, emergencyReqID).Error; err != nil {
				return errors.New("emergency request not found")
			}
			if req.Status != "searching_historical" {
				return errors.New("this emergency request is no longer available")
			}

			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", driverUserID).Error; err != nil {
				return errors.New("driver profile not found")
			}
			var selectedVehicle models.DriverVehicle
			if err := tx.First(&selectedVehicle, "id = ? AND driver_id = ?", acceptReq.VehicleID, driver.ID).Error; err != nil {
				return errors.New("vehicle not found or does not belong to you")
			}
			
			var startLocation, endLocation models.Location
			startLocation, _ = FindNearestLocation(tx, req.OriginLat, req.OriginLng)
			endLocation, _ = FindNearestLocation(tx, req.DestLat, req.DestLng)
			if startLocation.ID == 0 || endLocation.ID == 0 {
				return errors.New("could not determine a valid path for the emergency trip")
			}
			
			newPath := models.Path{
				Name: fmt.Sprintf("Emergency Path for Passenger %d", req.PassengerID),
				Locations: []*models.Location{&startLocation, &endLocation},
				DriverID: &driverUserID,
			}
			if err := tx.Create(&newPath).Error; err != nil { return err }
			var passenger models.User
			if err := tx.First(&passenger, req.PassengerID).Error; err != nil { return errors.New("passenger not found") }
			if float64(passenger.Balance) < req.Amount { return errors.New("passenger has insufficient balance") }
			passenger.Balance -= int64(req.Amount)
			if err := tx.Save(&passenger).Error; err != nil { return err }

			newTrip := models.Trip{
				DriverID:           driverUserID,
				PathID:             newPath.ID,
				CarType:            selectedVehicle.VehicleType,
				Capacity:           selectedVehicle.Seats - req.Seats,
				Amount:             req.Amount / float64(req.Seats), 
				Status:             "booked",
				ScheduledStartTime: time.Now().Add(5 * time.Minute),
			}
			if err := tx.Create(&newTrip).Error; err != nil { return err }
			
			newReservation := models.Reservation{
				TripID:            newTrip.ID,
				PassengerID:       req.PassengerID,
				Status:            "confirmed",
				Amount:            req.Amount,
				EscrowStatus:      "pending",
				Seats:             req.Seats,
				DropoffLocationID: endLocation.ID,
			}
			if err := tx.Create(&newReservation).Error; err != nil { return err }

			req.Status = "matched"
			req.MatchedDriverID = &driverUserID
			req.MatchedTripID = &newTrip.ID
			if err := tx.Save(&req).Error; err != nil { return err }
			
			newTripData = newTrip
			return nil
		})
		
		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}

		// TODO: ส่ง Notification แจ้งผู้โดยสารว่าเจอรถแล้ว
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Emergency trip created successfully!",
			"trip": newTripData,
		})
	}
}

func FindNearestLocation(tx *gorm.DB, lat float64, lng float64) (models.Location, error) {
	var nearestLocation models.Location

	err := tx.Raw(`
		SELECT *,
			   (6371 * ACOS(COS(RADIANS(?)) * COS(RADIANS(lat)) * COS(RADIANS(lng) - RADIANS(?)) + SIN(RADIANS(?)) * SIN(RADIANS(lat)))) AS distance
		FROM locations
		ORDER BY distance
		LIMIT 1;
	`, lat, lng, lat).Scan(&nearestLocation).Error

	if err != nil {
		return models.Location{}, err
	}

	return nearestLocation, nil
}