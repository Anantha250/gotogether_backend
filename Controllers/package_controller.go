package controllers

import (
	"Softdev_Backend/models"
	"errors"
	"time"
	"math"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"fmt"
)

type CreateDailyPackageRequest struct {
	VehicleID      uint     `json:"vehicle_id" validate:"required"`
	PathID         uint     `json:"path_id" validate:"required"`
	Dates          []string `json:"dates" validate:"required,min=1"`
	DepartureTime  string   `json:"departure_time" validate:"required"` 
}

type SearchAndBookPackageRequest struct {
	PickupLocationID  uint   `json:"pickup_location_id" validate:"required"`
	DropoffLocationID uint   `json:"dropoff_location_id" validate:"required"`
	Date              string `json:"date" validate:"required"` 
	SeatsRequired     int    `json:"seats_required" validate:"required,gte=1"`
}

func CreateDailyPackage(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		var req CreateDailyPackageRequest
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
				return errors.New("vehicle not found or does not belong to this driver")
			}
			
			var path models.Path
			if err := tx.Preload("Locations").First(&path, "id = ? AND driver_id = ?", req.PathID, driver.ID).Error; err != nil {
				return errors.New("path not found or does not belong to this driver")
			}
			if len(path.Locations) < 2 {
				return errors.New("path must have at least two locations to calculate price")
			}

			startLoc := path.Locations[0]
			endLoc := path.Locations[len(path.Locations)-1]
			distance := Haversine(startLoc.Lat, startLoc.Lng, endLoc.Lat, endLoc.Lng)

			var ratePerKm float64
			switch vehicle.VehicleType {
			case "motorcycle": ratePerKm = 5.0
			case "car": ratePerKm = 10.0
			case "suv": ratePerKm = 15.0
			}
			
			amount := distance * ratePerKm
			const minimumTripPrice = 20.0
			if amount < minimumTripPrice {
				amount = minimumTripPrice
			}

			pricePerSeat := amount / float64(vehicle.Seats)
			if vehicle.Seats == 0 { 
				pricePerSeat = amount
			}

			for _, dateStr := range req.Dates {
				packageDate, err := time.Parse("2006-01-02", dateStr)
				if err != nil {
					return fmt.Errorf("invalid date format: %s", dateStr)
				}
				var existingPackage models.DailyPackage
				if tx.First(&existingPackage, "driver_id = ? AND path_id = ? AND DATE(package_date) = ?", driver.ID, req.PathID, packageDate.Format("2006-01-02")).Error == nil {
					continue
				}

				newPackage := models.DailyPackage{
					DriverID:       driver.ID,
					VehicleID:      req.VehicleID,
					PathID:         req.PathID,
					PackageDate:    packageDate,
					DepartureTime:  req.DepartureTime,
					PricePerSeat:   math.Round(pricePerSeat*100) / 100,
					OriginalSeats:  vehicle.Seats,
					AvailableSeats: vehicle.Seats,
					Status:         "open_for_booking",
				}
				if err := tx.Create(&newPackage).Error; err != nil {
					return err
				}
			}
			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{"message": "Daily packages created successfully."})
	}
}

func SearchAndBookPackage(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		var req SearchAndBookPackageRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
		}
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		var createdReservation models.Reservation
		err := db.Transaction(func(tx *gorm.DB) error {
			targetDate, _ := time.Parse("2006-01-02", req.Date)
			
			var candidatePathIDs []uint
			tx.Table("path_locations").
				Select("path_id").
				Where("location_id IN ?", []uint{req.PickupLocationID, req.DropoffLocationID}).
				Group("path_id").
				Having("COUNT(DISTINCT location_id) = 2").
				Pluck("path_id", &candidatePathIDs)

			if len(candidatePathIDs) == 0 {
				return errors.New("no paths found covering both locations")
			}
			tx.Clauses(clause.Locking{Strength: "UPDATE"})


			var selectedPackage models.DailyPackage
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("path_id IN ?", candidatePathIDs).
				Where("DATE(package_date) = ? AND available_seats >= ? AND status = ?", targetDate.Format("2006-01-02"), req.SeatsRequired, "open_for_booking").
				First(&selectedPackage).Error

			if err != nil {
				return errors.New("no available packages found for the selected route and date")
			}
			
			var passenger models.User
			if err := tx.First(&passenger, passengerID).Error; err != nil { return errors.New("passenger not found") }

			totalPrice := selectedPackage.PricePerSeat * float64(req.SeatsRequired)
			if float64(passenger.Balance) < totalPrice { return errors.New("insufficient balance") }
			passenger.Balance -= int64(totalPrice)
			if err := tx.Save(&passenger).Error; err != nil { return err }

			createdReservation = models.Reservation{
				DailyPackageID:    &selectedPackage.ID,
				PassengerID:       passengerID,
				Status:            "confirmed",
				Amount:            totalPrice,
				EscrowStatus:      "pending",
				Seats:             req.SeatsRequired,
				DropoffLocationID: req.DropoffLocationID,
			}
			if err := tx.Create(&createdReservation).Error; err != nil { return err }

			selectedPackage.AvailableSeats -= req.SeatsRequired
			if selectedPackage.AvailableSeats == 0 {
				selectedPackage.Status = "full"
			}
			return tx.Save(&selectedPackage).Error
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusCreated).JSON(createdReservation)
	}
}

func GetAllOpenPackages(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var packages []models.DailyPackage
		if err := db.Preload("Driver.User").Preload("Vehicle").Preload("Path").
			Where("status = ? AND package_date >= ?", "open_for_booking", time.Now().Format("2006-01-02")).
			Order("package_date asc").
			Find(&packages).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve packages"})
		}
		return c.Status(fiber.StatusOK).JSON(packages)
	}
}

func GetDailyPackageByID(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		packageID := c.Params("id")
		var dailyPackage models.DailyPackage
		if err := db.Preload("Driver.User").Preload("Vehicle").Preload("Path").Preload("Reservations.Passenger").First(&dailyPackage, packageID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Package not found"})
		}
		return c.Status(fiber.StatusOK).JSON(dailyPackage)
	}
}

func GetMyCreatedPackages(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		var driver models.Driver
		if err := db.First(&driver, "user_id = ?", driverUserID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Driver profile not found"})
		}
		
		var packages []models.DailyPackage
		if err := db.Preload("Path").Preload("Reservations").
			Where("driver_id = ?", driver.ID).
			Order("package_date desc").
			Find(&packages).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your packages"})
		}
		return c.Status(fiber.StatusOK).JSON(packages)
	}
}

func GetMyPackageReservations(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		var reservations []models.Reservation
		if err := db.Preload("DailyPackage.Driver.User").Preload("DailyPackage.Path").
			Where("passenger_id = ? AND daily_package_id IS NOT NULL", passengerID).
			Order("created_at desc").
			Find(&reservations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your package bookings"})
		}
		return c.Status(fiber.StatusOK).JSON(reservations)
	}
}

func CancelPackageReservation(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)
		reservationID, _ := c.ParamsInt("id")

		err := db.Transaction(func(tx *gorm.DB) error {
			var reservation models.Reservation
			if err := tx.Preload("DailyPackage").First(&reservation, "id = ? AND passenger_id = ?", reservationID, passengerID).Error; err != nil {
				return errors.New("reservation not found or you are not the owner")
			}
			if reservation.Status != "confirmed" {
				return errors.New("this reservation cannot be cancelled")
			}
			
			var passenger models.User
			tx.First(&passenger, passengerID)
			passenger.Balance += int64(reservation.Amount)
			if err := tx.Save(&passenger).Error; err != nil { return err }

			var dailyPackage models.DailyPackage
			if err := tx.First(&dailyPackage, reservation.DailyPackageID).Error; err != nil {
				return errors.New("daily package not found")
			}
			dailyPackage.AvailableSeats += reservation.Seats
			if dailyPackage.Status == "full" {
				dailyPackage.Status = "open_for_booking"
			}
			if err := tx.Save(&dailyPackage).Error; err != nil { return err }

			reservation.Status = "cancelled"
			reservation.EscrowStatus = "refunded"
			return tx.Save(&reservation).Error
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Your booking has been cancelled successfully"})
	}
}