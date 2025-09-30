// Controller/driver.go
package controllers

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

type AddVehicleRequest struct {
	VehicleType  string `json:"vehicle_type" validate:"required,oneof=motorcycle car suv"`
	ModelVehicle string `json:"model_vehicle" validate:"required"`
	LicensePlate string `json:"license_plate" validate:"required"`
	Seats        int    `json:"seats" validate:"required,gte=1"`
	Description  string `json:"description" validate:"required"` 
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

func AddVehicle(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var req AddVehicleRequest // ใช้ Struct ที่แก้ไขแล้ว
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}
		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}


		var newVehicle models.DriverVehicle
		err := db.Transaction(func(tx *gorm.DB) error {
			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", userID).Error; err != nil {
				return errors.New("driver profile not found")
			}

			var vehicleCount int64
			tx.Model(&models.DriverVehicle{}).Where("driver_id = ?", driver.ID).Count(&vehicleCount)
			if vehicleCount >= 3 {
				return errors.New("vehicle limit reached: you cannot add more than 3 vehicles")
			} 
			
			var existingVehicle models.DriverVehicle
			if err := tx.Where("license_plate = ?", req.LicensePlate).First(&existingVehicle).Error; err == nil {
				return errors.New("license plate already exists in the system")
			}

			newVehicle = models.DriverVehicle{
				DriverID:     driver.ID,
				VehicleType:  req.VehicleType,
				ModelVehicle: req.ModelVehicle,
				LicensePlate: req.LicensePlate,
				Seats:        req.Seats,
				Description:  req.Description,  
				IsActive:     false,         
			}

			if err := tx.Create(&newVehicle).Error; err != nil {
				return errors.New("failed to save the new vehicle")
			}

			return nil
		})
		
		if err != nil {
			if err.Error() == "driver profile not found" {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "vehicle limit reached: you cannot add more than 3 vehicles" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
			}
			if err.Error() == "license plate already exists in the system" {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
		}

		return c.Status(fiber.StatusCreated).JSON(newVehicle)
	}
}

