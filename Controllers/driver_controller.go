// Controller/driver.go
package Controller

import (
	"Softdev_Backend/models"
	"errors"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DriverRequest struct {
	DrivingLicense string `json:"driving_license"`

	VehicleType  string `json:"vehicle_type"`
	ModelVehicle string `json:"model_vehicle"`
	LicensePlate string `json:"license_plate"`
	Seats        int    `json:"seats"`
	Description  string `json:"description"`
}

func ApplyDriver(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var body DriverRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
		}

		if body.DrivingLicense == "" || body.VehicleType == "" || body.LicensePlate == "" || body.ModelVehicle == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "DrivingLicense, VehicleType, LicensePlate, and ModelVehicle are required"})
		}

		var user models.User
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.First(&user, userID).Error; err != nil {
				return errors.New("user not found")
			}

			if user.Role == "driver" {
				return errors.New("user is already a driver")
			}

			driver := models.Driver{
				UserID:         userID,
				DrivingLicense: body.DrivingLicense,
			}
			if err := tx.Create(&driver).Error; err != nil {
				return errors.New("failed to create driver profile")
			}

			vehicle := models.DriverVehicle{
				DriverID:     driver.ID,
				VehicleType:  body.VehicleType,
				ModelVehicle: body.ModelVehicle,
				LicensePlate: body.LicensePlate,
				Seats:        body.Seats,
				Description:  body.Description,
			}
			if err := tx.Create(&vehicle).Error; err != nil {
				return errors.New("failed to create vehicle profile, license plate might already exist")
			}

			user.Role = "driver"
			if err := tx.Save(&user).Error; err != nil {
				return errors.New("failed to update user role")
			}

			return nil
		})

		if err != nil {
			if err.Error() == "user not found" {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "user is already a driver" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}
		var finalDriverData models.Driver
		db.Preload("Vehicles").First(&finalDriverData, "user_id = ?", userID)

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Driver application successful!",
			"role":    user.Role,
			"driver":  finalDriverData,
		})
	}
}

func GetDriverTripHistory(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		// ตรวจสอบ user และ role
		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
		}
		if user.Role != "driver" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access denied: not a driver"})
		}

		// ดึง trip ของ driver
		var trips []models.Trip
		if err := db.
			Preload("Driver").
			Preload("Path").
			Where("driver_id = ?", userID).
			Order("created_at desc").
			Find(&trips).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch driver trip history"})
		}

		// แปลงข้อมูลเป็น response DTO
		var response []fiber.Map
		for _, trip := range trips {
			response = append(response, fiber.Map{
				"trip_id":              trip.ID,
				"amount":               trip.Amount,
				"status":               trip.Status,
				"car_type":             trip.CarType,
				"capacity":             trip.Capacity,
				"driver_vehicle":       trip.DriverVehicle,
				"path_name":            trip.Path.Name,
				"distance_km":          trip.DistanceKm,
				"duration_sec":         trip.DurationSec,
				"scheduled_start_time": trip.ScheduledStartTime,
				"created_at":           trip.CreatedAt,
			})
		}

		return c.JSON(fiber.Map{
			"message": "Driver trip history fetched successfully",
			"trips":   response,
		})
	}
}
