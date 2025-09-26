package Controller

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"
	"errors"
	"fmt"
	"strconv"
	"time"

	// "strconv"

	"math"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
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
	PathName           string            `json:"path_name"`
	Locations          []LocationRequest `json:"locations" validate:"required,min=2"`
	ScheduledStartTime time.Time         `json:"scheduled_start_time" validate:"required"`
}

type DriverConfirmationRequest struct {
	Action string `json:"action" validate:"required,oneof=confirm reject"`
	Reason string `json:"reason,omitempty"`
}

type LocationConfirmationRequest struct {
	CurrentLat float64 `json:"current_lat" validate:"required,min=-90,max=90"`
	CurrentLng float64 `json:"current_lng" validate:"required,min=-180,max=180"`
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

		if len(req.Locations) < 2 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "A trip must have at least a start and an end location"})
		}

		var trip models.Trip

		err := db.Transaction(func(tx *gorm.DB) error {
			var driver models.Driver
			if err := tx.Preload("Vehicles", "is_active = ?", true).First(&driver, "user_id = ?", userID).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return errors.New("forbidden: user is not a driver")
				}
				return errors.New("database error while finding driver")
			}

			if len(driver.Vehicles) == 0 {
				return errors.New("driver does not have an active vehicle selected")
			}
			activeVehicle := driver.Vehicles[0]

			var newLocations []*models.Location
			for _, locReq := range req.Locations {
				newLoc := models.Location{
					Name:   locReq.Name,
					Lat:    locReq.Lat,
					Lng:    locReq.Lng,
					UserID: userID,
				}
				newLocations = append(newLocations, &newLoc)
			}
			if err := tx.Create(&newLocations).Error; err != nil {
				return errors.New("failed to create locations")
			}

			pathName := req.PathName
			if pathName == "" {
				pathName = fmt.Sprintf("Path from %s to %s", newLocations[0].Name, newLocations[len(newLocations)-1].Name)
			}

			newPath := models.Path{
				Name:      pathName,
				Locations: newLocations,
			}
			if err := tx.Create(&newPath).Error; err != nil {
				return errors.New("failed to create path")
			}

			startLoc := newLocations[0]
			endLoc := newLocations[len(newLocations)-1]
			distance := Haversine(startLoc.Lat, startLoc.Lng, endLoc.Lat, endLoc.Lng)

			ratePerKm := 10.0
			switch activeVehicle.VehicleType {
			case "motorcycle":
				ratePerKm = 5.0
			case "car":
				ratePerKm = 10.0
			case "suv":
				ratePerKm = 15.0
			}
			amount := distance * ratePerKm

			trip = models.Trip{
				DriverID:           userID,
				PathID:             newPath.ID,
				CarType:            activeVehicle.VehicleType,
				DriverVehicleID:    activeVehicle.ID, //add
				Capacity:           activeVehicle.Seats,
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
			if err.Error() == "forbidden: user is not a driver" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "driver does not have an active vehicle selected" {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		var resultTrip models.Trip
		err = db.Preload("Path.Locations").Preload("Driver").Preload("Passenger").First(&resultTrip, trip.ID).Error
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve the created trip"})
		}

		return c.Status(fiber.StatusCreated).JSON(resultTrip)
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

		err = db.Preload("Path.Locations").Preload("Driver").Preload("Passenger").First(&trip, tripID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Trip not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
		}

		return c.JSON(trip)
	}
}

func BookTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Preload("Driver").First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return err
			}

			if trip.DriverID == passengerID {
				return errors.New("you cannot book your own trip")
			}
			if trip.Status != "available" {
				return errors.New("this trip is no longer available")
			}
			if trip.Capacity <= 0 {
				return errors.New("this trip is full")
			}

			// ต้องจองก่อนเวลาเริ่มทริปอย่างน้อย 30 นาที
			if trip.ScheduledStartTime.Before(time.Now().Add(30 * time.Minute)) {
				return errors.New("booking must be made at least 30 minutes before the trip starts")
			}

			var passenger models.User
			if err := tx.First(&passenger, passengerID).Error; err != nil {
				return errors.New("passenger not found")
			}
			if passenger.Balance < int64(trip.Amount) {
				return errors.New("insufficient balance")
			}

			passenger.Balance -= int64(trip.Amount)
			if err := tx.Save(&passenger).Error; err != nil {
				return errors.New("failed to deduct balance from passenger")
			}

			reservation := models.Reservation{
				TripID:       uint(tripID),
				PassengerID:  passengerID,
				Status:       "pending_driver_confirmation",
				Amount:       trip.Amount,
				EscrowStatus: "pending",
			}
			if err := tx.Create(&reservation).Error; err != nil {
				return errors.New("failed to create reservation")
			}

			trip.Capacity -= 1
			if trip.Capacity == 0 {
				trip.Status = "booked"
			} else {
				trip.Status = "booked"
			}

			trip.PassengerID = &passengerID

			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status")
			}

			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Trip booked successfully! Funds are held in escrow.", "id": tripID})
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
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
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

			switch req.Action {
			case "confirm":

				reservation.Status = "confirmed"

				if tripToUpdate.Capacity == 0 {
					tripToUpdate.PassengerID = &reservation.PassengerID
					tripToUpdate.Status = "booked"
				} else {
					tripToUpdate.Status = "booked"
				}

			case "reject":

				reservation.Status = "rejected"
				reservation.EscrowStatus = "refunded"

				var passenger models.User
				if err := tx.First(&passenger, reservation.PassengerID).Error; err != nil {
					return errors.New("passenger not found for refund")
				}
				passenger.Balance += int64(reservation.Amount)
				if err := tx.Save(&passenger).Error; err != nil {
					return errors.New("failed to refund passenger after rejection")
				}

				tripToUpdate.Capacity += 1
				if tripToUpdate.Status == "booked" && tripToUpdate.Capacity > 0 {
					tripToUpdate.Status = "available"
				}
				if tripToUpdate.PassengerID != nil && *tripToUpdate.PassengerID == reservation.PassengerID {
					tripToUpdate.PassengerID = nil
				}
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
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": fmt.Sprintf("Reservation %s successfully.", req.Action)})
	}
}

func DriverMarkTripAsCompleted(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		var req LocationConfirmationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Preload("Path.Locations").First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return err
			}

			if trip.DriverID != driverUserID {
				return errors.New("unauthorized: only the trip driver can mark this trip as completed")
			}

			if trip.Status != "booked" {
				return errors.New("trip cannot be marked as completed in its current status")
			}

			if len(trip.Path.Locations) == 0 {
				return errors.New("trip has no defined locations")
			}
			endLocation := trip.Path.Locations[len(trip.Path.Locations)-1]

			distance := Haversine(req.CurrentLat, req.CurrentLng, endLocation.Lat, endLocation.Lng)

			const toleranceKm = 0.1
			if distance > toleranceKm {
				return errors.New("driver is not close enough to the destination to mark trip as completed")
			}

			trip.Status = "pending_passenger_confirmation"
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status to pending_passenger_confirmation")
			}

			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Trip marked as completed by driver. Waiting for passenger confirmation."})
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
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			// Preload Path.Locations เพื่อดึงจุดปลายทางมาเปรียบเทียบ
			if err := tx.Preload("Path.Locations").First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return err
			}

			if trip.PassengerID == nil || *trip.PassengerID != passengerUserID {
				return errors.New("unauthorized: you are not the passenger of this trip")
			}

			if trip.Status != "pending_passenger_confirmation" {
				return errors.New("trip is not in a state to confirm arrival")
			}

			//ตรวจสอบพิกัดGPS
			if len(trip.Path.Locations) == 0 {
				return errors.New("trip has no defined locations")
			}
			endLocation := trip.Path.Locations[len(trip.Path.Locations)-1] // จุดปลายทางสุดท้าย

			// คำนวณระยะห่างระหว่างพิกัด Passenger กับจุดปลายทาง
			distance := Haversine(req.CurrentLat, req.CurrentLng, endLocation.Lat, endLocation.Lng)

			// กำหนดขอบเขตการยอมรับของแอพเรา
			const toleranceKm = 0.1
			if distance > toleranceKm {
				return errors.New("you are not close enough to the destination to confirm arrival")
			}

			var reservation models.Reservation
			if err := tx.Where("id = ? AND passenger_id = ? AND status = ? AND escrow_status = ?", tripID, passengerUserID, "confirmed", "pending").First(&reservation).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("no active pending reservation found for this passenger on this trip")
				}
				return errors.New("failed to find pending reservation")
			}

			var driver models.User
			if err := tx.First(&driver, trip.DriverID).Error; err != nil {
				return errors.New("driver not found for payout")
			}

			driver.Balance += int64(reservation.Amount)
			if err := tx.Save(&driver).Error; err != nil {
				return errors.New("failed to credit balance to driver")
			}

			reservation.EscrowStatus = "released_to_driver"
			if err := tx.Save(&reservation).Error; err != nil {
				return errors.New("failed to update reservation escrow status")
			}

			now := time.Now()
			reservation.DropoffTime = &now //เวลาลง
			if err := tx.Save(&reservation).Error; err != nil {
				return errors.New("failed to update dropoff time")
			}

			trip.Status = "completed"
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status to completed")
			}

			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Arrival confirmed and funds released to driver!"})
	}
}

func CancelTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		reservationID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var reservation models.Reservation
			if err := tx.Preload("Trip").Preload("Trip.Driver").Preload("Passenger").First(&reservation, reservationID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("reservation not found")
				}
				return errors.New("database error while finding reservation")
			}

			if reservation.Trip.ID == 0 {
				return errors.New("associated trip not found for this reservation")
			}

			if reservation.PassengerID != userID && reservation.Trip.DriverID != userID {
				return errors.New("unauthorized: you can only cancel your own booking or trip")
			}

			if reservation.Status == "cancelled" {
				return errors.New("this reservation has already been cancelled")
			}
			if reservation.EscrowStatus == "released_to_driver" {
				return errors.New("cannot cancel, funds have already been released to the driver")
			}

			if reservation.Trip.Status == "completed" || reservation.Trip.Status == "pending_passenger_confirmation" {
				return errors.New("cannot cancel, trip has already been completed or is awaiting passenger's arrival confirmation")
			}

			refundAmount := 0.0

			isPassengerCancel := (reservation.PassengerID == userID)
			isDriverCancel := (reservation.Trip.DriverID == userID)

			now := time.Now()

			if isDriverCancel {
				refundAmount = reservation.Amount

			} else if isPassengerCancel {
				if reservation.CreatedAt.Add(30 * time.Minute).After(now) {
					refundAmount = reservation.Amount
				} else {

					refundAmount = reservation.Amount * 0.5

					driver := reservation.Trip.Driver
					driver.Balance += int64(reservation.Amount - refundAmount)
					if err := tx.Save(&driver).Error; err != nil {
						return errors.New("failed to compensate driver for passenger's late cancellation")
					}
				}
			}

			if refundAmount > 0 {
				passenger := reservation.Passenger
				passenger.Balance += int64(refundAmount)
				if err := tx.Save(&passenger).Error; err != nil {
					return errors.New("failed to refund passenger")
				}
			}

			reservation.Status = "cancelled"
			if refundAmount == reservation.Amount {
				reservation.EscrowStatus = "refunded"
			} else if refundAmount > 0 && refundAmount < reservation.Amount {
				reservation.EscrowStatus = "partially_refunded"
			} else {
				reservation.EscrowStatus = "no_refund"
			}

			if err := tx.Save(&reservation).Error; err != nil {
				return errors.New("failed to update reservation status")
			}

			var tripToUpdate models.Trip
			if err := tx.First(&tripToUpdate, reservation.TripID).Error; err != nil {
				return errors.New("failed to find associated trip to update")
			}

			tripToUpdate.Capacity += 1

			if tripToUpdate.Status == "booked" && tripToUpdate.Capacity > 0 {
				tripToUpdate.Status = "available"
			}

			if tripToUpdate.PassengerID != nil && *tripToUpdate.PassengerID == reservation.PassengerID {
				tripToUpdate.PassengerID = nil
			}

			if err := tx.Save(&tripToUpdate).Error; err != nil {
				return errors.New("failed to update trip after cancellation")
			}

			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Reservation cancelled successfully."})
	}
}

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
