// Controller/driver.go
package controllers

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"
	"errors"
	"regexp"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DriverRequest struct {
	DrivingLicense string `json:"driving_license"`

	VehicleType  string `json:"vehicle_type" validate:"required,oneof=motorcycle car suv"`
	ModelVehicle string `json:"model_vehicle" validate:"required"`
	LicensePlate string `json:"license_plate" validate:"required"`
	Seats        int    `json:"seats" validate:"required,gte=1"`
	Description  string `json:"description" validate:"required"`
}

type AddVehicleRequest struct {
	VehicleType  string `json:"vehicle_type" validate:"required,oneof=motorcycle car suv"`
	ModelVehicle string `json:"model_vehicle" validate:"required"`
	LicensePlate string `json:"license_plate" validate:"required"`
	Seats        int    `json:"seats" validate:"required,gte=1"`
	Description  string `json:"description" validate:"required"`
}

type ApplyDriverResponse struct {
	Message string        `json:"message"`
	Role    string        `json:"role"`
	Driver  models.DriverSwagger `json:"driver"`
}

type LinkBankAccountRequest struct {
	BankAccountName   string `json:"bank_account_name" validate:"required" example:"Anantachai Jarnjuea"`
	BankAccountNumber string `json:"bank_account_number" validate:"required" example:"1234567890"`
	BankName          string `json:"bank_name" validate:"required" example:"SCB"`
	BankCode          string `json:"bank_code" example:"014"`
}

// ApplyDriver godoc
// @Summary      Apply to become a driver
// @Description  Create a driver profile and register a vehicle for the user
// @Tags         Driver
// @Accept       json
// @Produce      json
// @Param        driver body DriverRequest true "Driver Application Request"
// @Success      201 {object} ApplyDriverResponse "Driver application successful"
// @Failure      400 {object} map[string]string "Invalid request or missing fields"
// @Failure      404 {object} map[string]string "User not found"
// @Failure      409 {object} map[string]string "User is already a driver"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /apply-driver [post]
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

		var driverData models.Driver
		db.Preload("Vehicles").First(&driverData, "user_id = ?", userID)

		finalDriverData := models.DriverSwagger{
			ID:             driverData.ID,
			UserID:         driverData.UserID,
			DrivingLicense: driverData.DrivingLicense,
			Vehicles:       make([]models.DriverVehicleSwagger, len(driverData.Vehicles)),
		}

		for i, v := range driverData.Vehicles {
			finalDriverData.Vehicles[i] = models.DriverVehicleSwagger{
				ID:           v.ID,
				DriverID:     v.DriverID,
				VehicleType:  v.VehicleType,
				ModelVehicle: v.ModelVehicle,
				LicensePlate: v.LicensePlate,
				Seats:        v.Seats,
				Description:  v.Description,
				IsActive:     v.IsActive,
			}
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Driver application successful!",
			"role":    user.Role,
			"driver":  finalDriverData,
		})
	}
}



// AddVehicle godoc
// @Summary      Add a new vehicle to driver profile
// @Description  Allows an existing driver to add a new vehicle (maximum 3 vehicles per driver)
// @Tags         Driver
// @Accept       json
// @Produce      json
// @Param        body  body      AddVehicleRequest  true  "Vehicle information"
// @Success      201   {object}  models.DriverSwagger "New vehicle added successfully"
// @Failure      400   {object}  ErrorResponse "Invalid input"
// @Failure      403   {object}  ErrorResponse "Vehicle limit reached"
// @Failure      404   {object}  ErrorResponse "Driver profile not found"
// @Failure      409   {object}  ErrorResponse "License plate already exists"
// @Failure      500   {object}  ErrorResponse "Internal server error"
// @Router       /driver/addVehicle [post]
func AddVehicle(db *gorm.DB) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userID := c.Locals("user_id").(uint)

        var req AddVehicleRequest
        if err := c.BodyParser(&req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
        }

        if err := validate.Struct(&req); err != nil {
            return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
        }

        var driverData models.Driver
        var newVehicle models.DriverVehicle

        err := db.Transaction(func(tx *gorm.DB) error {
            if err := tx.Preload("Vehicles").First(&driverData, "user_id = ?", userID).Error; err != nil {
                return errors.New("driver profile not found")
            }
            if len(driverData.Vehicles) >= 3 {
                return errors.New("vehicle limit reached: you cannot add more than 3 vehicles")
            }

            var existingVehicle models.DriverVehicle
            if err := tx.Where("license_plate = ?", req.LicensePlate).First(&existingVehicle).Error; err == nil {
                return errors.New("license plate already exists in the system")
            }

            newVehicle = models.DriverVehicle{
                DriverID:     driverData.ID,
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
            switch err.Error() {
            case "driver profile not found":
                return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
            case "vehicle limit reached: you cannot add more than 3 vehicles":
                return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
            case "license plate already exists in the system":
                return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
            default:
                return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
            }
        }

        driverData.Vehicles = append(driverData.Vehicles, newVehicle)

        driverSwagger := models.DriverSwagger{
            ID:             driverData.ID,
            UserID:         driverData.UserID,
            DrivingLicense: driverData.DrivingLicense,
            Vehicles:       make([]models.DriverVehicleSwagger, len(driverData.Vehicles)),
        }

        for i, v := range driverData.Vehicles {
            driverSwagger.Vehicles[i] = models.DriverVehicleSwagger{
                ID:           v.ID,
                DriverID:     v.DriverID,
                VehicleType:  v.VehicleType,
                ModelVehicle: v.ModelVehicle,
                LicensePlate: v.LicensePlate,
                Seats:        v.Seats,
                Description:  v.Description,
                IsActive:     v.IsActive,
            }
        }

        return c.Status(fiber.StatusCreated).JSON(fiber.Map{
            "message": "Vehicle added successfully!",
            "driver":  driverSwagger,
        })
    }
}


// @Summary      Get driver trip history
// @Description  Allows an authenticated driver to fetch their trip history, including reservations and reviews.
// @Tags         Driver
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer JWT token"
// @Success      200 {object} map[string]interface{} "Driver trip history fetched successfully"
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      403 {object} map[string]string "Access denied: not a driver"
// @Failure      404 {object} map[string]string "User not found"
// @Failure      500 {object} map[string]string "Failed to fetch driver trip history"
// @Security     JWT
// @Router       /driver/history [get]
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

		// ดึง trip ของ driver พร้อม preload relations
		var trips []models.Trip
		if err := db.
			Preload("Driver").
			Preload("DriverVehicle").
			Preload("Path").
			Preload("Reservations").
			Where("driver_id = ?", userID).
			Order("created_at desc").
			Find(&trips).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch driver trip history"})
		}

		var response []dto.DriverTripResponse
		for _, trip := range trips {
			// Map DriverVehicle
			var driverVehicle dto.DriverVehicleResponse
			if trip.DriverVehicle.ID != 0 {
				driverVehicle = dto.DriverVehicleResponse{
					DriverID:     trip.DriverVehicle.DriverID,
					VehicleType:  trip.DriverVehicle.VehicleType,
					ModelVehicle: trip.DriverVehicle.ModelVehicle,
					LicensePlate: trip.DriverVehicle.LicensePlate,
					Seats:        trip.DriverVehicle.Seats,
					Description:  trip.DriverVehicle.Description,
				}
			}

			// Map Reservations
			var reservations []dto.ReservationResponse
			for _, r := range trip.Reservations {
				reservations = append(reservations, dto.ReservationResponse{
					ID:          r.ID,
					PassengerID: r.PassengerID,
					Seats:       r.Seats,
					Status:      r.Status,
					Amount:      r.Amount,
				})
			}

			// Map Reviews จาก Review
			var review []models.Review
			if err := db.Where("trip_id = ? AND score > 0", trip.ID).Find(&review).Error; err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reviews"})
			}
			var reviews []dto.ReviewResponse
			for _, r := range review {
				reviews = append(reviews, dto.ReviewResponse{
					Score:   r.Score,
					Comment: r.Detail,
				})
			}

			resp := dto.DriverTripResponse{
				TripID:   trip.ID,
				Status:   trip.Status,
				PathName: trip.Path.Name,
				Capacity: trip.Capacity,
				Driver: dto.UserResponse{
					Name:           trip.Driver.Name,
					ProfilePicture: trip.Driver.ProfilePicture,
				},
				DriverVehicle:      driverVehicle,
				Amount:             trip.Amount,
				Reservations:       reservations,
				Reviews:            reviews,
				DistanceKm:         trip.DistanceKm,
				DurationSec:        trip.DurationSec,
				ScheduledStartTime: trip.ScheduledStartTime,
			}

			response = append(response, resp)
		}

		return c.JSON(fiber.Map{
			"message": "Driver trip history fetched successfully",
			"trips":   response,
		})
	}
}

// @Summary      Link Bank Account
// @Description  Allows driver to link or update their single bank account information
// @Tags         Driver
// @Accept       json
// @Produce      json
// @Param        body body LinkBankAccountRequest true "Bank account details"
// @Success      200 {object} map[string]string "Bank account linked successfully"
// @Failure      400 {object} map[string]string "Invalid input"
// @Failure      403 {object} map[string]string "Only drivers can link bank accounts"
// @Failure      404 {object} map[string]string "Driver not found"
// @Router       /driver/linkbank [post]
func LinkBankAccount(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var req LinkBankAccountRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
		}

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
		}
		if user.Role != models.RoleDriver {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Only drivers can link bank accounts"})
		}

		var driver models.Driver
		if err := db.Where("user_id = ?", userID).First(&driver).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Driver not found"})
		}

		if !regexp.MustCompile(`^[0-9]{10,12}$`).MatchString(req.BankAccountNumber) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Bank account number must be 10–12 digits"})
		}

		if driver.BankAccountNumber == req.BankAccountNumber {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "This account is already linked",
			})
		}

		var existing models.Driver
		if err := db.Where("bank_account_number = ? AND id != ?", req.BankAccountNumber, driver.ID).First(&existing).Error; err == nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "This bank account number is already linked to another driver",
			})
		}

		driver.BankAccountName = req.BankAccountName
		driver.BankAccountNumber = req.BankAccountNumber
		driver.BankName = req.BankName
		driver.BankCode = req.BankCode

		if err := db.Save(&driver).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to link bank account"})
		}

		return c.JSON(fiber.Map{
			"message":        "Bank account linked successfully",
			"bank_name":      driver.BankName,
			"account_number": driver.BankAccountNumber,
		})
	}
}
