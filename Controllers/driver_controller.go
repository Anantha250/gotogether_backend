// Controller/driver.go
package Controller

import (
    "Softdev_Backend/models"
    "github.com/gofiber/fiber/v2"
    "gorm.io/gorm"
)

type DriverRequest struct {
    VehicleType    string `json:"vehicle_type"`
    LicensePlate   string `json:"license_plate"`
    DrivingLicense string `json:"driving_license"`
}

func ApplyDriver(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userID := c.Locals("user_id").(uint)

        var body DriverRequest
        if err := c.BodyParser(&body); err != nil {
            return c.Status(400).JSON(fiber.Map{"error": "Invalid request"})
        }

		if body.VehicleType == "" || body.LicensePlate == "" || body.DrivingLicense == "" {
            return c.Status(400).JSON(fiber.Map{"error": "All fields are required"})
        }

        var user models.User
        if err := db.First(&user, userID).Error; err != nil {
            return c.Status(404).JSON(fiber.Map{"error": "User not found"})
        }

        if user.Role == "driver" {
            return c.JSON(fiber.Map{"message": "Already a driver"})
        }

        driver := models.Driver{
            UserID:         user.ID,
            VehicleType:    body.VehicleType,
            LicensePlate:   body.LicensePlate,
            DrivingLicense: body.DrivingLicense,
        }

        if err := db.Create(&driver).Error; err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "Failed to create driver profile"})
        }

        user.Role = "driver"
        if err := db.Save(&user).Error; err != nil {
            return c.Status(500).JSON(fiber.Map{"error": "Failed to update user role"})
        }

        return c.JSON(fiber.Map{
            "message": "Driver profile created successfully",
            "role":    user.Role,
            "driver":  driver,
        })
    }
}
