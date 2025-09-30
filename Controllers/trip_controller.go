package controllers

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	// "strconv"

	"math"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"encoding/json"

	"github.com/hibiken/asynq"
)

var validate = validator.New()

type ReviewRequest struct {
	Score   uint   `json:"score"`
	Comment string `json:"comment"`
}

type LocationRequest struct {
	Name string  `json:"name" validate:"required"`
	Lat  float64 `json:"lat" validate:"required"`
	Lng  float64 `json:"lng" validate:"required"`
}

type TripCreationRequest struct {
	PathName           string    `json:"path_name"`
	LocationIDs        []uint    `json:"location_ids" validate:"required,min=2"`
	ScheduledStartTime time.Time `json:"scheduled_start_time" validate:"required"`
	VehicleID          uint      `json:"vehicle_id" validate:"required"`
	AvailableSeats     int       `json:"available_seats,omitempty"`
}

type DriverConfirmationRequest struct {
	Action string `json:"action" validate:"required,oneof=confirm reject"`
	Reason string `json:"reason,omitempty"`
}

type LocationConfirmationRequest struct {
	CurrentLat float64 `json:"current_lat" validate:"required,min=-90,max=90"`
	CurrentLng float64 `json:"current_lng" validate:"required,min=-180,max=180"`
}

type FindAndJoinRequest struct {
	OriginLat float64 `json:"origin_lat" validate:"required"`
	OriginLng float64 `json:"origin_lng" validate:"required"`
	DestLat   float64 `json:"dest_lat" validate:"required"`
	DestLng   float64 `json:"dest_lng" validate:"required"`

	DesiredDepartureTime *time.Time `json:"desired_departure_time,omitempty"`
	SeatsRequired        int        `json:"seats_required" validate:"gte=1"`
	VehicleType          *string    `json:"vehicle_type,omitempty"`
}

func CreateTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var req TripCreationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}

		if len(req.LocationIDs) < 2 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "A trip must have at least a start and an end location"})
		}

		if req.ScheduledStartTime.Before(time.Now().Add(30 * time.Minute)) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Scheduled start time must be at least 30 minutes from now"})
		}

		var trip models.Trip

		err := db.Transaction(func(tx *gorm.DB) error {
			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", userID).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return errors.New("forbidden: user is not a driver")
				}
				return errors.New("database error while finding driver")
			}

			var selectedVehicle models.DriverVehicle
			if err := tx.First(&selectedVehicle, req.VehicleID).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return errors.New("vehicle not found")
				}
				return errors.New("database error while finding vehicle")
			}

			if selectedVehicle.DriverID != driver.ID {
				return errors.New("unauthorized: this vehicle does not belong to you")
			}

			var tripCapacity int
			if req.AvailableSeats > 0 {
				if req.AvailableSeats > selectedVehicle.Seats {
					return errors.New("available seats cannot exceed the vehicle's maximum capacity")
				}
				tripCapacity = req.AvailableSeats
			} else {
				tripCapacity = selectedVehicle.Seats
			}

			var selectedLocations []*models.Location
			if err := tx.Where("id IN ?", req.LocationIDs).Find(&selectedLocations).Error; err != nil {
				return errors.New("failed to retrieve selected locations")
			}
			if len(selectedLocations) != len(req.LocationIDs) {
				return errors.New("one or more selected locations were not found")
			}

			orderedLocations := make([]*models.Location, len(req.LocationIDs))
			locationMap := make(map[uint]*models.Location)
			for _, loc := range selectedLocations {
				locationMap[loc.ID] = loc
			}
			for i, locID := range req.LocationIDs {
				if loc, ok := locationMap[locID]; ok {
					orderedLocations[i] = loc
				} else {
					return fmt.Errorf("location with ID %d not found after query", locID)
				}
			}

			pathName := req.PathName
			if pathName == "" {
				pathName = fmt.Sprintf("Path from %s to %s", orderedLocations[0].Name, orderedLocations[len(orderedLocations)-1].Name)
			}
			newPath := models.Path{
				Name:      pathName,
				Locations: orderedLocations,
				DriverID:  &userID,
			}
			if err := tx.Create(&newPath).Error; err != nil {
				return errors.New("failed to create path")
			}

			startLoc := orderedLocations[0]
			endLoc := orderedLocations[len(orderedLocations)-1]
			distance := Haversine(startLoc.Lat, startLoc.Lng, endLoc.Lat, endLoc.Lng)

			ratePerKm := 10.0
			switch selectedVehicle.VehicleType {
			case "motorcycle":
				ratePerKm = 5.0
			case "car":
				ratePerKm = 10.0
			case "suv":
				ratePerKm = 15.0
			}
			amount := distance * ratePerKm

			const minimumTripPrice = 20.0
			if amount < minimumTripPrice {
				amount = minimumTripPrice
			}

			trip = models.Trip{
				DriverID:           userID,
				PathID:             newPath.ID,
				CarType:            selectedVehicle.VehicleType,
				Capacity:           tripCapacity,
				Amount:             math.Round(amount*100) / 100,
				Status:             "available",
				DistanceKm:         math.Round(distance*100) / 100,
				DurationSec:        int(distance / 50 * 3600),
				ScheduledStartTime: req.ScheduledStartTime,
			}

			if err := tx.Create(&trip).Error; err != nil {
				return errors.New("failed to create the final trip record")
			}

			return nil
		})

		if err != nil {
			switch err.Error() {
			case "forbidden: user is not a driver":
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
			case "unauthorized: this vehicle does not belong to you":
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			case "vehicle not found", "one or more selected locations were not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "available seats cannot exceed the vehicle's maximum capacity":
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		var resultTrip models.Trip
		err = db.Preload("Path", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Locations")
		}).Preload("Driver").First(&resultTrip, trip.ID).Error
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve the created trip for display"})
		}

		return c.Status(fiber.StatusCreated).JSON(resultTrip)
	}
}

func GetVehiclesByDriverID(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		var driver models.Driver
		if err := db.Preload("Vehicles", "is_active = ?", true).First(&driver, "user_id = ?", userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Driver profile not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error while retrieving vehicles"})
		}
		return c.JSON(driver.Vehicles)
	}
}



func GetAllLocations(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        var locations []models.Location
        if err := db.Find(&locations).Error; err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve locations"})
        }
        return c.JSON(locations)
    }
}

func GetALLTrips(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var trips []models.Trip
		if err := db.Preload("Path.Locations").Preload("Driver").Preload("Passenger").Find(&trips).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Database error"})
		}
		return c.JSON(trips)
	}
}

func GetTripByID(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		idStr := c.Params("id")
		tripID, err := strconv.Atoi(idStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		var trip models.Trip

		err = db.Preload("Path", func(db *gorm.DB) *gorm.DB {
			return db.Preload("Locations")
		}).Preload("Driver").Preload("Reservations", func(db *gorm.DB) *gorm.DB {

			return db.Where("status = ? OR status = ?", "confirmed", "completed").Preload("Passenger")
		}).First(&trip, tripID).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Trip not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error: " + err.Error()}) // เพิ่ม error.Error() เพื่อ debug ได้ง่ายขึ้น
		}

		return c.JSON(trip)
	}
}

func FindAndJoinTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)

		var req FindAndJoinRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}
		if req.SeatsRequired == 0 {
			req.SeatsRequired = 1
		}
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}

		query := db.Preload("Path.Locations").Preload("Driver").
			Where("status = ?", "available")
		query = query.Where("capacity >= ?", req.SeatsRequired)
		if req.VehicleType != nil && *req.VehicleType != "" {
			query = query.Where("car_type = ?", *req.VehicleType)
		}
		if req.DesiredDepartureTime != nil {
			timeWindow := 30 * time.Minute
			startTime := req.DesiredDepartureTime.Add(-timeWindow)
			endTime := req.DesiredDepartureTime.Add(timeWindow)
			query = query.Where("scheduled_start_time BETWEEN ? AND ?", startTime, endTime)
		} else {
			query = query.Where("scheduled_start_time > ?", time.Now())
		}

		var availableTrips []models.Trip
		if err := query.Find(&availableTrips).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error while searching for trips"})
		}

		var foundTrip models.Trip
		var bestDropoffIndex = -1
		const toleranceKm = 0.5

		for _, trip := range availableTrips {
			pickupLocationIndex := -1

			for i, loc := range trip.Path.Locations {
				if Haversine(req.OriginLat, req.OriginLng, loc.Lat, loc.Lng) <= toleranceKm {
					pickupLocationIndex = i
					break
				}
			}

			if pickupLocationIndex != -1 {
				minDistance := math.MaxFloat64
				currentBestIndex := -1

				for i := pickupLocationIndex; i < len(trip.Path.Locations); i++ {
					loc := trip.Path.Locations[i]
					distance := Haversine(req.DestLat, req.DestLng, loc.Lat, loc.Lng)

					if distance < minDistance {
						minDistance = distance
						currentBestIndex = i
					}
				}

				if minDistance <= toleranceKm {
					bestDropoffIndex = currentBestIndex
				}
			}

			if pickupLocationIndex != -1 && bestDropoffIndex != -1 {
				foundTrip = trip
				break
			}
		}

		if foundTrip.ID == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "No suitable trips found."})
		}

		if foundTrip.ID == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "No suitable trips found at the moment."})
		}

		var createdReservation models.Reservation
		err := db.Transaction(func(tx *gorm.DB) error {
			var tripToBook models.Trip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&tripToBook, foundTrip.ID).Error; err != nil {
				return errors.New("could not lock trip for booking")
			}
			if tripToBook.Status != "available" || tripToBook.Capacity < req.SeatsRequired {
				return errors.New("this trip is no longer available for the required seats")
			}
			var passenger models.User
			if err := tx.First(&passenger, passengerID).Error; err != nil {
				return errors.New("passenger not found")
			}
			totalAmount := tripToBook.Amount * float64(req.SeatsRequired)
			if float64(passenger.Balance) < totalAmount {
				return errors.New("insufficient balance")
			}
			passenger.Balance -= int64(totalAmount)
			if err := tx.Save(&passenger).Error; err != nil {
				return errors.New("failed to deduct balance")
			}

			passengerDropoffLocation := foundTrip.Path.Locations[bestDropoffIndex]

			reservation := models.Reservation{
				TripID:              tripToBook.ID,
				PassengerID:         passengerID,
				Status:              "pending_driver_confirmation",
				Amount:              totalAmount,
				EscrowStatus:        "pending",
				Seats:               req.SeatsRequired,
				RequestedPickupLat:  req.OriginLat,
				RequestedPickupLng:  req.OriginLng,
				RequestedDropoffLat: req.DestLat,
				RequestedDropoffLng: req.DestLng,
				DropoffLocationID:   passengerDropoffLocation.ID,
			}

			if err := tx.Create(&reservation).Error; err != nil {
				return errors.New("failed to create reservation")
			}
			createdReservation = reservation

			tripToBook.Capacity -= req.SeatsRequired
			if tripToBook.Capacity <= 0 {
				tripToBook.Status = "booked"
			}
			if err := tx.Save(&tripToBook).Error; err != nil {
				return errors.New("failed to update trip status")
			}

			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":     "Successfully found a trip! Waiting for driver confirmation.",
			"reservation": createdReservation,
		})
	}
}

func ConfirmReservation(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)

		reservationID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
		}

		var req DriverConfirmationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		var reservation models.Reservation
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Preload("Trip.Driver").First(&reservation, reservationID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("reservation not found")
				}
				return errors.New("database error while finding reservation")
			}

			if reservation.Trip.DriverID != driverUserID {
				return errors.New("unauthorized: only the trip driver can confirm/reject this reservation")
			}

			if reservation.Status != "pending_driver_confirmation" {
				return errors.New("this reservation is not in a pending confirmation state")
			}

			var tripToUpdate models.Trip
			if err := tx.First(&tripToUpdate, reservation.TripID).Error; err != nil {
				return errors.New("failed to find associated trip")
			}

			var passengerToUpdate models.User
			if req.Action == "reject" {
				if err := tx.First(&passengerToUpdate, reservation.PassengerID).Error; err != nil {
					return errors.New("passenger not found for refund")
				}
			}

			switch req.Action {
			case "confirm":

				reservation.Status = "confirmed"

				if err := tx.Save(&reservation).Error; err != nil {
					return errors.New("failed to update reservation status")
				}

			case "reject":
				reservation.Status = "rejected"
				reservation.EscrowStatus = "refunded"

				passengerToUpdate.Balance += int64(reservation.Amount)
				if err := tx.Save(&passengerToUpdate).Error; err != nil {
					return errors.New("failed to refund passenger after rejection")
				}

				tripToUpdate.Capacity += 1
				if tripToUpdate.Status == "booked" && tripToUpdate.Capacity > 0 {
					tripToUpdate.Status = "available"
				}

			default:
				return errors.New("invalid action specified")
			}

			if err := tx.Save(&reservation).Error; err != nil {
				return errors.New("failed to update reservation status")
			}

			if err := tx.Save(&tripToUpdate).Error; err != nil {
				return errors.New("failed to update trip after confirmation/rejection")
			}

			return nil
		})

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "unauthorized: only the trip driver can confirm/reject this reservation" ||
				err.Error() == "this reservation is not in a pending confirmation state" ||
				err.Error() == "invalid action specified" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": fmt.Sprintf("Reservation %s successfully.", req.Action)})
	}
}

func StartTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return errors.New("database error while finding trip")
			}

			if trip.DriverID != driverUserID {
				return errors.New("unauthorized: you are not the driver of this trip")
			}

			if trip.Status != "available" && trip.Status != "booked" {
				return errors.New("trip cannot be started in its current state")
			}

			// if time.Now().Before(trip.ScheduledStartTime) {
			// 	 return errors.New("it's not time to start the trip yet")
			// }

			trip.Status = "in_progress"
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status")
			}

			return nil
		})

		if err != nil {
			if err.Error() == "unauthorized: you are not the driver of this trip" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "trip not found" {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "trip cannot be started in its current state" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Trip started successfully!"})
	}
}

func PassengerConfirmArrival(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerUserID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		var req LocationConfirmationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			// 1. ค้นหา "Reservation" ของผู้โดยสารคนนี้ใน Trip นี้โดยเฉพาะ
			var passengerReservation models.Reservation
			err := tx.Preload("DropoffLocation").Preload("Trip.Driver"). // **สำคัญ: Preload "DropoffLocation"**
											Where("trip_id = ? AND passenger_id = ?", tripID, passengerUserID).
											First(&passengerReservation).Error
			if err != nil {
				return errors.New("unauthorized: you do not have an active reservation for this trip")
			}

			if passengerReservation.Trip.Status != "in_progress" && passengerReservation.Trip.Status != "pending_passenger_confirmation" {
				return errors.New("trip is not in a state to confirm arrival")
			}
			if passengerReservation.Status != "confirmed" {
				return errors.New("this reservation is not active")
			}
			if passengerReservation.EscrowStatus == "released_to_driver" {
				return errors.New("this reservation has already been completed")
			}

			distance := Haversine(req.CurrentLat, req.CurrentLng, passengerReservation.DropoffLocation.Lat, passengerReservation.DropoffLocation.Lng)
			const toleranceKm = 0.2 // 200 เมตร
			if distance > toleranceKm {
				return errors.New("you are not close enough to your destination to confirm arrival")
			}

			now := time.Now()
			passengerReservation.DropoffTime = &now //เวลาลง
			if err := tx.Save(&passengerReservation).Error; err != nil {
				return errors.New("failed to update dropoff time")
			}

			passengerReservation.Status = "completed"
			passengerReservation.EscrowStatus = "released_to_driver"
			if err := tx.Save(&passengerReservation).Error; err != nil {
				return errors.New("failed to update reservation status")
			}
			driver := passengerReservation.Trip.Driver
			driver.Balance += int64(passengerReservation.Amount)
			if err := tx.Save(&driver).Error; err != nil {
				return errors.New("failed to credit balance to driver")
			}

			var incompleteReservationsCount int64
			tx.Model(&models.Reservation{}).
				Where("trip_id = ? AND status != ?", tripID, "completed").
				Count(&incompleteReservationsCount)

			if incompleteReservationsCount == 0 {
				var tripToUpdate models.Trip
				if err := tx.First(&tripToUpdate, tripID).Error; err != nil {
					return errors.New("could not find trip to mark as completed")
				}

				tripToUpdate.Status = "completed"
				if err := tx.Save(&tripToUpdate).Error; err != nil {
					return errors.New("failed to update trip status to completed")
				}
			}

			return nil
		})

		if err != nil {

		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Arrival confirmed successfully for your reservation!"})
	}
}

func GetMyPaths(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var myPaths []models.Path
		if err := db.Preload("Locations").Where("driver_id = ?", userID).Find(&myPaths).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your paths"})
		}

		return c.JSON(myPaths)
	}
}

func CancelReservation(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerUserID := c.Locals("user_id").(uint)
		reservationID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var reservation models.Reservation
			if err := tx.Preload("Trip.Driver").Preload("Passenger").First(&reservation, reservationID).Error; err != nil {
				return errors.New("reservation not found")
			}

			if reservation.PassengerID != passengerUserID {
				return errors.New("unauthorized: you can only cancel your own reservation")
			}
			if reservation.Status != "confirmed" && reservation.Status != "pending_driver_confirmation" {
				return errors.New("this reservation cannot be cancelled in its current state")
			}
			if reservation.Trip.Status == "in_progress" || reservation.Trip.Status == "completed" {
				return errors.New("cannot cancel a trip that is already in progress or completed")
			}

			const cancellationWindow = 30 * time.Minute
			const penaltyRate = 0.5
			cancellationDeadline := reservation.Trip.ScheduledStartTime.Add(-cancellationWindow)

			var tripToUpdate models.Trip
			if err := tx.First(&tripToUpdate, reservation.TripID).Error; err != nil {
				return errors.New("associated trip not found")
			}
			tripToUpdate.Capacity += reservation.Seats
			if tripToUpdate.Status == "booked" {
				tripToUpdate.Status = "available"
			}

			if time.Now().After(cancellationDeadline) {
				penaltyAmount := reservation.Amount * penaltyRate
				refundAmount := reservation.Amount - penaltyAmount
				compensation := penaltyAmount

				reservation.Passenger.Balance += int64(refundAmount)
				reservation.Trip.Driver.Balance += int64(compensation)

				reservation.Status = "cancelled_with_penalty"
				reservation.EscrowStatus = "refunded_partially"

			} else {
				reservation.Passenger.Balance += int64(reservation.Amount)
				reservation.Status = "cancelled"
				reservation.EscrowStatus = "refunded"
			}

			if err := tx.Save(&reservation.Passenger).Error; err != nil {
				return err
			}
			if err := tx.Save(&reservation.Trip.Driver).Error; err != nil {
				return err
			}
			if err := tx.Save(&reservation).Error; err != nil {
				return err
			}
			if err := tx.Save(&tripToUpdate).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			if err.Error() == "unauthorized: you can only cancel your own reservation" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "reservation not found" || err.Error() == "associated trip not found" {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "this reservation cannot be cancelled in its current state" ||
				err.Error() == "cannot cancel a trip that is already in progress or completed" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Your reservation has been successfully cancelled."})
	}
}

func CancelTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Preload("Driver").Preload("Reservations.Passenger").First(&trip, tripID).Error; err != nil {
				return errors.New("trip not found")
			}

			if trip.DriverID != driverUserID {
				return errors.New("unauthorized: you can only cancel your own trip")
			}
			if trip.Status != "available" && trip.Status != "booked" {
				return errors.New("this trip cannot be cancelled in its current state")
			}

			const cancellationWindow = 30 * time.Minute
			const driverPenalty = 50.00
			cancellationDeadline := trip.ScheduledStartTime.Add(-cancellationWindow)

			if time.Now().After(cancellationDeadline) {
				trip.Driver.Balance -= driverPenalty
				if err := tx.Save(&trip.Driver).Error; err != nil {
					return err
				}
			}
			for _, res := range trip.Reservations {
				if res.Status == "confirmed" {
					emergencyReq := models.EmergencyTripRequest{
						PassengerID:    res.PassengerID,
						OriginalTripID: trip.ID,
						OriginLat:      res.RequestedPickupLat,
						OriginLng:      res.RequestedPickupLng,
						DestLat:        res.RequestedDropoffLat,
						DestLng:        res.RequestedDropoffLng,
						Amount:         res.Amount,
						Seats:          res.Seats,
						Status:         "searching_active",
						ExpiryTime:     time.Now().Add(15 * time.Minute),
					}
					if err := tx.Create(&emergencyReq).Error; err != nil {
						fmt.Printf("ERROR: Failed to create emergency request for passenger %d: %v\n", res.PassengerID, err)
					}
					redisAddr := os.Getenv("REDIS_ADDR")
					if redisAddr == "" {
						redisAddr = "localhost:6379"
					}
					client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
					defer client.Close()

					payload, err := json.Marshal(map[string]interface{}{"request_id": emergencyReq.ID})
					if err != nil {
						fmt.Printf("ERROR: Failed to create emergency task payload: %v\n", err)
					} else {
						task := asynq.NewTask("emergency:process", payload)
						if _, err := client.Enqueue(task); err != nil {
							fmt.Printf("ERROR: Failed to enqueue emergency task: %v\n", err)
						} else {
							fmt.Printf("Successfully enqueued task for emergency request ID: %d\n", emergencyReq.ID)
						}
					}
				}
			}

			for _, res := range trip.Reservations {
				res.Passenger.Balance += int64(res.Amount)

				res.Status = "cancelled_by_driver"
				res.EscrowStatus = "refunded"

				if err := tx.Save(&res.Passenger).Error; err != nil {
					return err
				}
				if err := tx.Save(&res).Error; err != nil {
					return err
				}
			}
			trip.Status = "cancelled"
			if err := tx.Save(&trip).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			if err.Error() == "unauthorized: you can only cancel your own trip" {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "trip not found" {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "this trip cannot be cancelled in its current state" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "The trip has been successfully cancelled. All passengers have been notified and refunded."})
	}
}

// func CancelTrip(db *gorm.DB) fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		userID := c.Locals("user_id").(uint) 
		
// 		reservationID, err := c.ParamsInt("id") 
// 		if err != nil {
// 			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
// 		}

// 		err = db.Transaction(func(tx *gorm.DB) error {
// 			var reservation models.Reservation
//             // Preload ข้อมูลทั้งหมดที่จำเป็น: Trip, Driver ของ Trip, Path ของ Trip พร้อม Locations, และ Passenger ของ Reservation
// 			if err := tx.Preload("Trip.Driver").Preload("Trip.Path.Locations").Preload("Passenger").First(&reservation, reservationID).Error; err != nil {
// 				if errors.Is(err, gorm.ErrRecordNotFound) {
// 					return errors.New("reservation not found")
// 				}
// 				return errors.New("database error while finding reservation")
// 			}

//             // ตรวจสอบว่า Trip ถูก Preload มาถูกต้องและมีข้อมูลครบถ้วน
//             if reservation.Trip.ID == 0 { 
//                 return errors.New("associated trip not found for this reservation")
//             }
//             if reservation.Trip.Path.ID == 0 || len(reservation.Trip.Path.Locations) == 0 {
//                 return errors.New("associated trip's path or locations not found")
//             }


// 			// ตรวจสอบสิทธิ์: ผู้ยกเลิกต้องเป็น Passenger ของ Reservation หรือ Driver ของ Trip
// 			if reservation.PassengerID != userID && reservation.Trip.DriverID != userID {
// 				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized: you can only cancel your own booking or trip"})
// 			}

// 			// ตรวจสอบสถานะที่ไม่สามารถยกเลิกได้
// 			if reservation.Status == "cancelled" {
// 				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "this reservation has already been cancelled"})
// 			}
// 			if reservation.EscrowStatus == "released_to_driver" {
// 				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "cannot cancel, funds have already been released to the driver"})
// 			}
//             // Trip ที่เสร็จสิ้นแล้ว หรือกำลังรอ Passenger ยืนยัน ไม่สามารถยกเลิกได้
// 			if reservation.Trip.Status == "completed" || reservation.Trip.Status == "pending_passenger_confirmation" {
// 				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "cannot cancel, trip has already been completed or is awaiting passenger's arrival confirmation"})
// 			}
//             // หาก Trip เริ่มเดินทางแล้ว (in_progress) ก็ไม่ควรยกเลิกได้
//             if reservation.Trip.Status == "in_progress" {
//                 return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "cannot cancel, trip is currently in progress"})
//             }

// 			// --- เตรียมการคำนวณการคืนเงิน ---
//             refundAmount := 0.0 // จำนวนเงินที่จะคืนให้ Passenger
            
//             isPassengerCancel := (reservation.PassengerID == userID)
//             isDriverCancel := (reservation.Trip.DriverID == userID)

//             now := time.Now()
            
//             // ใช้เพื่ออ้างอิงถึง Trip ที่จะอัปเดตสถานะ
//             var tripToUpdate models.Trip
//             if err := tx.First(&tripToUpdate, reservation.TripID).Error; err != nil {
//                 return errors.New("failed to find associated trip to update")
//             }


//             if isDriverCancel {
//                 // Policy: Driver ยกเลิก -> คืนเงินให้ Passenger เต็มจำนวนเสมอ
//                 refundAmount = reservation.Amount 
                
//                 // *** กรณีพิเศษ: Driver ยกเลิกหลัง 30 นาทีสุดท้ายก่อน ScheduledStartTime ***
//                 thresholdTime := tripToUpdate.ScheduledStartTime.Add(-30 * time.Minute)
                
//                 if now.After(thresholdTime) && now.Before(tripToUpdate.ScheduledStartTime) {
//                     // สร้าง Emergency Trip Request
//                     startLoc := reservation.Trip.Path.Locations[0]
//                     endLoc := reservation.Trip.Path.Locations[len(reservation.Trip.Path.Locations)-1]

// 					emergencyRequest := models.EmergencyTripRequest{
// 						PassengerID:    reservation.PassengerID,
// 						OriginalTripID: &reservation.TripID,
// 						StartLocation:  models.LatLng{Lat: startLoc.Lat, Lng: startLoc.Lng},
// 						EndLocation:    models.LatLng{Lat: endLoc.Lat, Lng: endLoc.Lng},
// 						Amount:         reservation.Amount,
// 						Status:         "pending",
// 						RequestedTime:  now,
// 						ExpiresAt:      now.Add(5 * time.Minute),
// 					}
// 					if err := tx.Create(&emergencyRequest).Error; err != nil {
// 						return errors.New("failed to create emergency trip request")
// 					}
//                 }
                
//                 tripToUpdate.Status = "cancelled" 

//             } else if isPassengerCancel {
//                 cancellationThreshold := tripToUpdate.ScheduledStartTime.Add(-30 * time.Minute)

//                 if now.After(cancellationThreshold) && now.Before(tripToUpdate.ScheduledStartTime) {
//                     refundAmount = reservation.Amount * 0.5 
                    
//                     driver := reservation.Trip.Driver 
// 					driver.Balance += int64(reservation.Amount - refundAmount)
//                     if err := tx.Save(&driver).Error; err != nil {
//                         return errors.New("failed to compensate driver for passenger's late cancellation")
//                     }
//                 } else if now.Before(cancellationThreshold) {
//                     refundAmount = reservation.Amount 
//                 } else {
//                     refundAmount = 0.0

//                     driver := reservation.Trip.Driver 
// 					driver.Balance += int64(reservation.Amount)
//                     if err := tx.Save(&driver).Error; err != nil {
//                         return errors.New("failed to compensate driver for passenger's post-start cancellation")
//                     }
//                 }
                
//                 tripToUpdate.Capacity += 1 


//                 if tripToUpdate.PassengerID != nil && *tripToUpdate.PassengerID == reservation.PassengerID {
//                     tripToUpdate.PassengerID = nil
//                 }

//                 if tripToUpdate.Status == "booked" && tripToUpdate.Capacity > 0 {
//                     tripToUpdate.Status = "available"
//                 }
//             }
            

// 			if refundAmount > 0 {
// 				passenger := reservation.Passenger 
// 				passenger.Balance += int64(refundAmount)
// 				if err := tx.Save(&passenger).Error; err != nil {
// 					return errors.New("failed to refund passenger")
// 				}
// 			}

// 			reservation.Status = "cancelled"
// 			if refundAmount == reservation.Amount {
// 				reservation.EscrowStatus = "refunded" 
// 			} else if refundAmount > 0 && refundAmount < reservation.Amount {
//                 reservation.EscrowStatus = "partially_refunded" 
//             } else { 
//                 reservation.EscrowStatus = "no_refund" 
//             }
			
// 			if err := tx.Save(&reservation).Error; err != nil {
// 				return errors.New("failed to update reservation status")
// 			}
            
//             if err := tx.Save(&tripToUpdate).Error; err != nil {
//                 return errors.New("failed to update trip after cancellation")
//             }

// 			return nil
// 		})

// 		if err != nil {
//             if err.Error() == "reservation not found" || err.Error() == "associated trip not found for this reservation" || err.Error() == "associated trip's path or locations not found" {
//                 return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
//             }
//             if errors.Is(err, gorm.ErrRecordNotFound) { 
//                 return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
//             }
//             if err.Error() == "unauthorized: you can only cancel your own booking or trip" {
//                 return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
//             }
//             if err.Error() == "this reservation has already been cancelled" ||
//                err.Error() == "cannot cancel, funds have already been released to the driver" ||
//                err.Error() == "cannot cancel, trip has already been completed or is awaiting passenger's arrival confirmation" ||
//                err.Error() == "cannot cancel, trip is currently in progress" {
//                 return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
//             }
// 			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
// 		}

// 		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Reservation cancelled successfully."})
// 	}
// }

func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0 // รัศมีโลก (กม.)
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

func UpdatePassengerLocation(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		reservationID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
		}

		var req LocationConfirmationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		var reservation models.Reservation
		if err := db.Preload("Trip.Path.Locations").First(&reservation, reservationID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Reservation not found"})
		}

		if reservation.PassengerID != passengerID {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		// Pickup point = Location แรก
		if len(reservation.Trip.Path.Locations) == 0 {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Trip has no defined locations"})
		}
		pickup := reservation.Trip.Path.Locations[0]

		distance := Haversine(req.CurrentLat, req.CurrentLng, pickup.Lat, pickup.Lng)

		// ถ้าอยู่ในรัศมี <= 100m และยังไม่มี BoardingTime → set
		if distance <= 0.1 && reservation.BoardingTime == nil {
			now := time.Now()
			reservation.BoardingTime = &now
			if err := db.Save(&reservation).Error; err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update boarding time"})
			}
			return c.JSON(fiber.Map{"message": "Passenger boarded successfully", "boarding_time": now})
		}

		return c.JSON(fiber.Map{
			"message":               "Location updated",
			"distance_to_pickup_km": distance,
			"boarding_time":         reservation.BoardingTime,
		})
	}
}

func ReviewDriver(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		tripIDParam := c.Params("id")
		tripIDUint, err := strconv.ParseUint(tripIDParam, 10, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid id"})
		}

		var body ReviewRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
		}

		if body.Score == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Rating is required"})
		}

		var trip models.Trip
		if err := db.Where("id = ?", uint(tripIDUint)).First(&trip).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Trip not found"})
		}

		review := models.Review{
			ReviewerUserID: userID,
			TripID:         &trip.ID,
			Detail:         body.Comment,
			Score:          body.Score,
		}

		if err := db.Create(&review).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not submit review", "detail": err.Error()})
		}

		response := dto.ReviewResponse{
			Score:   review.Score,
			Comment: review.Detail,
		}

		return c.JSON(fiber.Map{
			"message": "Review submitted successfully",
			"review":  response,
		})
	}
}
