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

type CreateInstantTripRequest struct {
	PickupLocationID  uint   `json:"pickup_location_id" validate:"required"`
	DropoffLocationID uint   `json:"dropoff_location_id" validate:"required"`
	VehicleType       string `json:"vehicle_type" validate:"required,oneof=motorcycle car suv"`
}

// @Summary      Create an Instant Trip Request
// @Description  Allows a passenger to create an urgent trip request, paying an extra fee. The request is posted on a board for drivers to accept.
// @Tags         Instant Trips
// @Accept       json
// @Produce      json
// @Param        trip_request body CreateInstantTripRequest true "Instant Trip Request Body"
// @Success      201 {object} models.InstantTripRequestSwagger "Successfully created the instant trip request"
// @Failure      400 {object} map[string]interface{} "Invalid input format or validation failed"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Failure      404 {object} map[string]interface{} "Location not found"
// @Failure      409 {object} map[string]interface{} "Insufficient balance or other conflict"
// @Router       /instant-trips [post]
func CreateInstantTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)

		var req CreateInstantTripRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
		}
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		var pickup, dropoff models.Location
		if db.First(&pickup, req.PickupLocationID).Error != nil ||
			db.First(&dropoff, req.DropoffLocationID).Error != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Location not found"})
		}

		var ratePerKm float64
		switch req.VehicleType {
		case "motorcycle":
			ratePerKm = 5.0
		case "car":
			ratePerKm = 10.0
		case "suv":
			ratePerKm = 15.0
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid vehicle type"})
		}

		distance := Haversine(pickup.Lat, pickup.Lng, dropoff.Lat, dropoff.Lng)
		basePrice := distance * ratePerKm

		const minimumTripPrice = 20.0
		basePrice = minimumTripPrice + basePrice

		instantFee := basePrice * 0.5
		totalPrice := basePrice + instantFee

		var newRequest models.InstantTripRequest

		err := db.Transaction(func(tx *gorm.DB) error {
			var passenger models.User
			if err := tx.First(&passenger, passengerID).Error; err != nil {
				return err
			}
			if float64(passenger.Balance) < totalPrice {
				return errors.New("insufficient balance")
			}

			passenger.Balance -= int64(totalPrice)
			if err := tx.Save(&passenger).Error; err != nil {
				return err
			}

			newRequest = models.InstantTripRequest{
				PassengerID:       passengerID,
				PickupLocationID:  req.PickupLocationID,
				DropoffLocationID: req.DropoffLocationID,
				VehicleType:       req.VehicleType,
				Price:             math.Round(totalPrice*100) / 100,
				Status:            "pending",
				ExpiryTime:        time.Now().Add(30 * time.Minute),
			}
			return tx.Create(&newRequest).Error
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}

		response := models.InstantTripRequestSwagger{
			ID:                newRequest.ID,
			PassengerID:       newRequest.PassengerID,
			PickupLocationID:  newRequest.PickupLocationID,
			DropoffLocationID: newRequest.DropoffLocationID,
			VehicleType:       newRequest.VehicleType,
			Price:             newRequest.Price,
			Status:            newRequest.Status,
			ExpiryTime:        newRequest.ExpiryTime,
			AcceptedDriverID:  newRequest.AcceptedDriverID,
			ResultingTripID:   newRequest.ResultingTripID,
		}

		return c.Status(fiber.StatusCreated).JSON(response)
	}
}


// @Summary      Get Instant Trip Board
// @Description  Allows drivers to see available instant trip requests. Can be filtered by vehicle_type.
// @Tags         Instant Trips
// @Produce      json
// @Param        vehicle_type query string false "Filter by vehicle type (motorcycle, car, suv)"
// @Success      200 {array} models.InstantTripRequestSwagger "A list of pending instant trip requests"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /instant-trips/board [get]
func GetInstantTripBoard(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		vehicleType := c.Query("vehicle_type")

		query := db.
			Preload("PickupLocation").
			Preload("DropoffLocation").
			Where("status = ? AND expiry_time > ?", "pending", time.Now()).
			Order("created_at desc")

		if vehicleType != "" {
			query = query.Where("vehicle_type = ?", vehicleType)
		}

		var requests []models.InstantTripRequest
		if err := query.Find(&requests).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch trip board"})
		}

		responses := make([]models.InstantTripRequestSwagger, len(requests))
		for i, r := range requests {
			responses[i] = models.InstantTripRequestSwagger{
				ID:                r.ID,
				PassengerID:       r.PassengerID,
				PickupLocationID:  r.PickupLocationID,
				DropoffLocationID: r.DropoffLocationID,
				VehicleType:       r.VehicleType,
				Price:             r.Price,
				Status:            r.Status,
				ExpiryTime:        r.ExpiryTime,
				AcceptedDriverID:  r.AcceptedDriverID,
				ResultingTripID:   r.ResultingTripID,
			}
		}

		return c.JSON(responses)
	}
}


// @Summary      Accept an Instant Trip
// @Description  Allows a driver to accept a pending instant trip request. This is a first-come, first-served action.
// @Tags         Instant Trips
// @Produce      json
// @Param        id path int true "Instant Trip Request ID"
// @Success      200 {object} models.TripSwagger "The newly created trip object"
// @Failure      400 {object} map[string]interface{} "Invalid request ID"
// @Failure      401 {object} map[string]interface{} "Unauthorized"
// @Failure      404 {object} map[string]interface{} "Request not found"
// @Failure      409 {object} map[string]interface{} "Request already accepted, expired, or other conflict"
// @Router       /instant-trips/{id}/accept [post]
func AcceptInstantTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)

		requestID, err := c.ParamsInt("id")
		if err != nil || requestID <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request ID"})
		}

		var resultingTrip models.Trip
		var pickupLocationID uint
		var dropoffLocationID uint

		err = db.Transaction(func(tx *gorm.DB) error {
			var req models.InstantTripRequest
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Preload("PickupLocation").
				Preload("DropoffLocation").
				First(&req, requestID).Error; err != nil {
				return errors.New("request not found")
			}

			if req.Status != "pending" {
				return errors.New("this request has already been accepted or has expired")
			}
			if req.ExpiryTime.Before(time.Now()) {
				req.Status = "expired"
				tx.Save(&req)
				return errors.New("this request has expired")
			}

			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", driverUserID).Error; err != nil {
				return errors.New("driver profile not found")
			}

			var vehicle models.DriverVehicle
			if err := tx.First(&vehicle, "driver_id = ? AND vehicle_type = ?", driver.ID, req.VehicleType).Error; err != nil {
				return fmt.Errorf("you do not have a registered vehicle of type '%s'", req.VehicleType)
			}

			distanceKm := Haversine(req.PickupLocation.Lat, req.PickupLocation.Lng, req.DropoffLocation.Lat, req.DropoffLocation.Lng)
			durationSec := int((distanceKm / 50.0) * 3600) 

			newPath := models.Path{
				Name:      fmt.Sprintf("Instant Trip Path #%d", req.ID),
				DriverID:  &driverUserID,
				Locations: []*models.Location{&req.PickupLocation, &req.DropoffLocation},
			}
			if err := tx.Create(&newPath).Error; err != nil {
				return err
			}

			resultingTrip = models.Trip{
				DriverID:           driverUserID,
				PathID:             newPath.ID,
				DriverVehicleID:    vehicle.ID,
				CarType:            req.VehicleType,
				Capacity:           vehicle.Seats - 1,
				Status:             "booked",
				ScheduledStartTime: time.Now(),
				Amount:             req.Price,
				DistanceKm:         math.Round(distanceKm*100) / 100,
				DurationSec:        durationSec,
				TripType:          "instant",
			}
			if err := tx.Create(&resultingTrip).Error; err != nil {
				return err
			}

			reservation := models.Reservation{
				TripID:            resultingTrip.ID,
				PassengerID:       req.PassengerID,
				Amount:            req.Price,
				EscrowStatus:      "pending",
				Status:            "confirmed",
				Seats:             1,
				PickupLocationID:  req.PickupLocationID,
				DropoffLocationID: req.DropoffLocationID,
			}
			if err := tx.Create(&reservation).Error; err != nil {
				return err
			}

			req.Status = "accepted"
			req.AcceptedDriverID = &driverUserID
			req.ResultingTripID = &resultingTrip.ID

			pickupLocationID = req.PickupLocationID
			dropoffLocationID = req.DropoffLocationID

			return tx.Save(&req).Error
		})


		if err != nil {
			switch err.Error() {
			case "request not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "driver profile not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "this request has already been accepted or has expired", "this request has expired":
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
		}

		response := fiber.Map{
			"id":                   resultingTrip.ID,
			"amount":               resultingTrip.Amount,
			"status":               resultingTrip.Status,
			"car_type":             resultingTrip.CarType,
			"capacity":             resultingTrip.Capacity,
			"distance_km":          resultingTrip.DistanceKm,
			"duration_sec":         resultingTrip.DurationSec,
			"scheduled_start_time": resultingTrip.ScheduledStartTime,
			"path": fiber.Map{
				"id":   resultingTrip.PathID,
				"name": fmt.Sprintf("Instant Trip Path #%d", requestID),
				"pickup_location_id":  pickupLocationID,
				"dropoff_location_id": dropoffLocationID,
			},
			"trip_type": resultingTrip.TripType,
		}

		return c.Status(fiber.StatusOK).JSON(response)
	}
}
