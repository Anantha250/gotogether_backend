package controllers

import (
	"Softdev_Backend/models"
	"Softdev_Backend/services"
	"Softdev_Backend/utils"
	"errors"
	"math"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type CreateDriverOfferRequest struct {
	VehicleID     uint             `json:"vehicle_id" validate:"required"`
	PathID        uint             `json:"path_id" validate:"required"`
	Dates         models.DayArray  `json:"dates" validate:"required"`
	DepartureTime models.DailyTime `json:"departure_time" validate:"required"`
}

type CreatePassengerRequestRequest struct {
	PickupLocationID  uint   `json:"pickup_location_id" validate:"required"`
	DropoffLocationID uint   `json:"dropoff_location_id" validate:"required"`
	Date              string `json:"date" validate:"required"`
	DesiredTimeStart  string `json:"desired_time_start" validate:"required"`
	DesiredTimeEnd    string `json:"desired_time_end" validate:"required"`
	SeatsRequired     int    `json:"seats_required" validate:"required,gte=1"`
}

// CreateDriverOffer สำหรับให้คนขับประกาศตัว
func CreateDriverOffer(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)

		var req CreateDriverOfferRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
		}
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		err := db.Transaction(func(tx *gorm.DB) error {
			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", driverUserID).Error; err != nil {
				return errors.New("driver profile not found")
			}
			var vehicle models.DriverVehicle
			if err := tx.First(&vehicle, "id = ? AND driver_id = ?", req.VehicleID, driver.ID).Error; err != nil {
				return errors.New("vehicle not found for this driver")
			}
			// var path models.Path
			// if err := tx.Preload("Locations").First(&path, "id = ? AND driver_id = ?", req.PathID, driverUserID).Error; err != nil {
			// 	return errors.New("path not found for this driver")
			// }
			path, err := utils.GetPathWithOrderedLocations(tx, req.PathID)
			if err != nil {
				return errors.New("path not found")
			}
			if len(path.Locations) < 2 {
				return errors.New("path is invalid for price calculation")
			}

			startLoc, endLoc := path.Locations[0], path.Locations[len(path.Locations)-1]
			distance := Haversine(startLoc.Lat, startLoc.Lng, endLoc.Lat, endLoc.Lng)

			var ratePerKm float64
			switch vehicle.VehicleType {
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

			var pricePerSeat float64
			if vehicle.Seats > 0 {
				pricePerSeat = amount / float64(vehicle.Seats)
			} else {
				pricePerSeat = amount
			}

			price := float32(math.Round(pricePerSeat*100) / 100) // Round to 2 decimal places

			newOffer := models.DriverOffer{
				DriverID:       driver.ID,
				VehicleID:      req.VehicleID,
				PathID:         req.PathID,
				Dates:          req.Dates,
				Time:           req.DepartureTime,
				PricePerSeat:   price,
				OriginalSeats:  vehicle.Seats,
				AvailableSeats: vehicle.Seats,
				Status:         false,
				ExpiresAt:      time.Now().Add(30 * 24 * time.Hour),
			}
			return tx.Create(&newOffer).Error
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Driver offer created successfully."})
	}
}

func CreatePassengerRequest(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		passengerPackage := &models.PassengerRequest{}
		if err := c.BodyParser(passengerPackage); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}
		passengerPackage.PassengerID = passengerID
		// Validate required fields
		if passengerPackage.PickupLocationID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "PickupLocationID is required",
			})
		}
		if passengerPackage.DropoffLocationID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "DropoffLocationID is required",
			})
		}
		if passengerPackage.VehicleType == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "VehicleType is required",
			})
		}

		var user models.User
		if err := db.First(&user, passengerID).Error; err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		var price int64
		switch passengerPackage.VehicleType {
		case "motorcycle":
			price = 650
		case "car":
			price = 1000
		case "suv":
			price = 1750
		}
		// Perform balance deduction and package creation atomically
		if err := db.Transaction(func(tx *gorm.DB) error {
			// Re-check and deduct balance atomically to avoid race conditions
			res := tx.Model(&models.User{}).
				Where("id = ? AND balance >= ?", passengerID, price).
				UpdateColumn("balance", gorm.Expr("balance - ?", price))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return fiber.NewError(fiber.StatusPaymentRequired, "Insufficient balance")
			}

			// add expiration time
			passengerPackage.ExpiresAt = time.Now().Add(30 * 24 * time.Hour)

			// Create the passenger package in database
			if err := tx.Create(&passengerPackage).Error; err != nil {
				return err
			}
			return nil
		}); err != nil {
			// If the error is an HTTP error from above, pass through its status
			if fe, ok := err.(*fiber.Error); ok {
				return c.Status(fe.Code).JSON(fiber.Map{"error": fe.Message})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		// Call daily matcher to match offers with this new request (for demo purpose)
		services.MatchOfferWithRequest(db)
		// Return the created package with ID
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"passenger_id": passengerPackage.PassengerID,
			"dates":        passengerPackage.Dates,
			"time":         passengerPackage.Time,
			"LocationIDs":  []uint{passengerPackage.PickupLocationID, passengerPackage.DropoffLocationID},
		})
	}
}

func GetMyDriverOffers(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)

		offers, err := utils.GetDriverOffersResponse(db, driverUserID)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your offers"})
		}
		// var driver models.Driver
		// if err := db.First(&driver, "user_id = ?", driverUserID).Error; err != nil {
		// 	return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Driver profile not found"})
		// }

		// var offers []dto.DriverOfferResponse
		// if err := db.Table("driver_offers").
		// 	Select("id, driver_id, vehicle_id, path_id, dates, time, price_per_seat, original_seats, available_seats, status").
		// 	Where("driver_id = ?", driver.ID).
		// 	Order("time desc").
		// 	Scan(&offers).Error; err != nil {
		// 	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your offers"})
		// }
		return c.Status(fiber.StatusOK).JSON(offers)
	}
}

func CancelDriverOffer(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		offerID, _ := c.ParamsInt("id")

		err := db.Transaction(func(tx *gorm.DB) error {
			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", driverUserID).Error; err != nil {
				return errors.New("driver not found")
			}

			var offer models.DriverOffer
			if err := tx.First(&offer, "id = ? AND driver_id = ?", offerID, driver.ID).Error; err != nil {
				return errors.New("offer not found or you are not the owner")
			}
			// if offer.Status != "open" {
			// 	return errors.New("cannot cancel an offer that is already full or cancelled")
			// }

			// offer.Status = "cancelled"
			return tx.Delete(&offer).Error // soft delete ยังอยู่ใน database
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Your offer has been cancelled successfully"})
	}
}

func GetMyPassengerRequests(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		var requests []models.PassengerRequest
		if err := db.Preload("PickupLocation").Preload("DropoffLocation").Preload("ResultingTrip").
			Where("passenger_id = ?", passengerID).
			Order("request_date desc").
			Find(&requests).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your requests"})
		}
		return c.Status(fiber.StatusOK).JSON(requests)
	}
}

func CancelPassengerRequest(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		requestID, _ := c.ParamsInt("id")

		var request models.PassengerRequest
		if err := db.First(&request, "id = ? AND passenger_id = ?", requestID, passengerID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Request not found or you are not the owner"})
		}
		// if request.Status != "pending" {
		// 	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Cannot cancel a request that has already been matched or expired"})
		// }

		// request.Status = "cancelled"
		if err := db.Delete(&request).Error; err != nil { // soft delete ยังอยู่ใน database
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to cancel request"})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Your request has been cancelled successfully"})
	}
}
