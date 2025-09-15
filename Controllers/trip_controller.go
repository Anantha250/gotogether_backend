package Controller

import (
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

type LocationRequest struct {
    Name string  `json:"name" validate:"required"`
    Lat  float64 `json:"lat" validate:"required"`
    Lng  float64 `json:"lng" validate:"required"`
}

type TripCreationRequest struct {
    PathName  string            `json:"path_name"`
    Locations []LocationRequest `json:"locations" validate:"required,min=2"`
	ScheduledStartTime time.Time `json:"scheduled_start_time" validate:"required"`
}

type DriverConfirmationRequest struct {
	Action        string `json:"action" validate:"required,oneof=confirm reject"` 
	Reason        string `json:"reason,omitempty"`                                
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
				DriverID:    userID,
				PathID:      newPath.ID, 
				CarType:     activeVehicle.VehicleType,
				Capacity:    activeVehicle.Seats,
				Amount:      math.Round(amount*100) / 100,
				Status:      "available",
				DistanceKm:  math.Round(distance*100) / 100,
				DurationSec: int(distance / 50 * 3600), 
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
		err = db.Preload("Path.Locations").Preload("Driver").First(&resultTrip, trip.ID).Error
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

func BookTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Preload("Driver").Preload("Reservations", "passenger_id = ? AND status != ?", passengerID, "cancelled").First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return err
			}

			if trip.DriverID == passengerID {
				return errors.New("you cannot book your own trip")
			}

            if len(trip.Reservations) > 0 {
                return errors.New("you already have an active reservation for this trip")
            }


			if trip.Status != "available" {
				return errors.New("this trip is no longer available for booking")
			}

			if trip.Capacity <= 0 {
				return errors.New("this trip is full")
			}

			if trip.ScheduledStartTime.Before(time.Now().Add(30 * time.Minute)) {
				return errors.New("booking must be made at least 30 minutes before the trip starts")
			}
			
			var passenger models.User
			if err := tx.First(&passenger, passengerID).Error; err != nil {
				return errors.New("passenger not found")
			}
			if float64(passenger.Balance) < trip.Amount { 
				return errors.New("insufficient balance")
			}
			
			passenger.Balance -= int64(trip.Amount)
			if err := tx.Save(&passenger).Error; err != nil {
				return errors.New("failed to deduct balance from passenger")
			}
			
			reservation := models.Reservation{
				TripID:        uint(tripID),
				PassengerID:   passengerID,
				Status:        "pending_driver_confirmation", 
				Amount:        trip.Amount, 
				EscrowStatus:  "pending",
			}
			if err := tx.Create(&reservation).Error; err != nil {
				return errors.New("failed to create reservation")
			}
			reservationID := reservation.ID
			
			trip.Capacity -= 1

			if trip.Capacity == 0 {
				trip.Status = "booked" 
			} else {
				trip.Status = "available" 
			}
			
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status")
			}

			c.Locals("reservation_id", reservationID)

			return nil
		})

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "you cannot book your own trip" || 
			   err.Error() == "this trip is no longer available for booking" ||
			   err.Error() == "this trip is full" ||
			   err.Error() == "booking must be made at least 30 minutes before the trip starts" ||
			   err.Error() == "insufficient balance" ||
			   err.Error() == "you already have an active reservation for this trip" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		reservationID := c.Locals("reservation_id")
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Trip booked successfully! Funds are held in escrow.", "reservation_id": reservationID}) // ควร return reservation_id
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
                if tripToUpdate.Status == "available" {
                    tripToUpdate.Status = "booked"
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

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Preload("Path.Locations").Preload("Reservations", "status = ?", "confirmed").First(&trip, tripID).Error; err != nil { 
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return err
			}

			if trip.DriverID != driverUserID {
				return errors.New("unauthorized: only the trip driver can mark this trip as completed")
			}

			if trip.Status != "booked" && trip.Status != "in_progress" { 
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


            if len(trip.Reservations) > 0 {
                trip.Status = "pending_passenger_confirmation"
            } else {
                trip.Status = "completed"
            }
            
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status to pending_passenger_confirmation")
			}

			return nil
		})

		if err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
            }
            if err.Error() == "unauthorized: only the trip driver can mark this trip as completed" ||
               err.Error() == "trip cannot be marked as completed in its current status" ||
               err.Error() == "trip has no defined locations" ||
               err.Error() == "driver is not close enough to the destination to mark trip as completed" {
                return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
            }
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

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Preload("Path.Locations").Preload("Driver").Preload("Reservations", "status = ? AND passenger_id = ?", "confirmed", passengerUserID).First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return err
			}

            if len(trip.Reservations) == 0 {
                return errors.New("unauthorized: you do not have an active reservation for this trip")
            }
            passengerReservation := trip.Reservations[0]

			if trip.Status != "pending_passenger_confirmation" {
				return errors.New("trip is not in a state to confirm arrival")
			}

			if len(trip.Path.Locations) == 0 {
				return errors.New("trip has no defined locations")
			}
			endLocation := trip.Path.Locations[len(trip.Path.Locations)-1] 

			distance := Haversine(req.CurrentLat, req.CurrentLng, endLocation.Lat, endLocation.Lng)
			
			const toleranceKm = 0.1
			if distance > toleranceKm {
				return errors.New("you are not close enough to the destination to confirm arrival")
			}

            if passengerReservation.EscrowStatus != "pending" {
                return errors.New("this reservation's funds have already been handled")
            }
            if passengerReservation.Status != "confirmed" {
                return errors.New("this reservation is not confirmed")
            }


			driver := trip.Driver
			driver.Balance += int64(passengerReservation.Amount) 
			if err := tx.Save(&driver).Error; err != nil {
				return errors.New("failed to credit balance to driver")
			}

			passengerReservation.EscrowStatus = "released_to_driver"
            passengerReservation.Status = "completed"
			if err := tx.Save(&passengerReservation).Error; err != nil {
				return errors.New("failed to update reservation escrow status")
			}

            var remainingPendingReservations []models.Reservation
            if err := tx.Where("trip_id = ? AND status = ? AND escrow_status = ?", tripID, "confirmed", "pending").Find(&remainingPendingReservations).Error; err != nil {
                return errors.New("failed to check for remaining pending reservations")
            }

            if len(remainingPendingReservations) == 0 {
                trip.Status = "completed"
                if err := tx.Save(&trip).Error; err != nil {
                    return errors.New("failed to update trip status to completed")
                }
            }

			return nil
		})

		if err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
            }
            if err.Error() == "unauthorized: you do not have an active reservation for this trip" ||
               err.Error() == "trip is not in a state to confirm arrival" ||
               err.Error() == "trip has no defined locations" ||
               err.Error() == "you are not close enough to the destination to confirm arrival" ||
               err.Error() == "no active pending reservation found for this passenger on this trip" ||
               err.Error() == "this reservation's funds have already been handled" ||
               err.Error() == "this reservation is not confirmed" {
                return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
            }
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Arrival confirmed and funds released to driver for your reservation!"})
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

