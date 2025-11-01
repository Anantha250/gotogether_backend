// Controller/driver.go
package controllers

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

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
	Message string               `json:"message"`
	Role    string               `json:"role"`
	Driver  models.DriverSwagger `json:"driver"`
}

type LinkBankAccountRequest struct {
	BankAccountName   string `json:"bank_account_name" validate:"required" example:"Anantachai Jarnjuea"`
	BankAccountNumber string `json:"bank_account_number" validate:"required" example:"1234567890"`
	BankName          string `json:"bank_name" validate:"required" example:"SCB"`
	BankCode          string `json:"bank_code" example:"014"`
}

// @Summary      Apply to become a driver
// @Description  Create a driver profile with driving license image and register a vehicle
// @Tags         Driver
// @Accept       multipart/form-data
// @Produce      json
// @Param        driving_license formData file true "Driving License Image"
// @Param        vehicle_type formData string true "Vehicle Type (motorcycle, car, suv)"
// @Param        license_plate formData string true "Vehicle License Plate"
// @Param        model_vehicle formData string true "Vehicle Model"
// @Param        seats formData int false "Number of seats"
// @Param        description formData string false "Vehicle description"
// @Success      201 {object} ApplyDriverResponse "Driver application successful"
// @Failure      400 {object} map[string]string "Invalid request or missing fields"
// @Failure      404 {object} map[string]string "User not found"
// @Failure      409 {object} map[string]string "User is already a driver"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /apply-driver [post]
func ApplyDriver(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		// รับไฟล์รูปใบขับขี่
		file, err := c.FormFile("driving_license")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Driving license image is required"})
		}

		vehicleType := c.FormValue("vehicle_type")
		licensePlate := c.FormValue("license_plate")
		modelVehicle := c.FormValue("model_vehicle")
		seatsStr := c.FormValue("seats")
		description := c.FormValue("description")

		if vehicleType == "" || licensePlate == "" || modelVehicle == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing required fields"})
		}

		seats := 0
		if seatsStr != "" {
			fmt.Sscanf(seatsStr, "%d", &seats)
		}

		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid file type, only JPG/PNG allowed"})
		}

		fileName := fmt.Sprintf("driver_%d_vehicle_%d_%d%s", userID, time.Now().UnixNano(), rand.Intn(1000), ext)
		savePath := filepath.Join("uploads", "licenses", fileName)

		if err := os.MkdirAll(filepath.Dir(savePath), 0755); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to create directory"})
		}

		if err := c.SaveFile(file, savePath); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to save file"})
		}

		var user models.User
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.First(&user, userID).Error; err != nil {
				return errors.New("user not found")
			}
			if user.Role == "driver" {
				return errors.New("user is already a driver")
			}

			driver := models.Driver{
				UserID:             userID,
				DrivingLicensePath: savePath,
			}
			if err := tx.Create(&driver).Error; err != nil {
				return errors.New("failed to create driver profile")
			}

			vehicle := models.DriverVehicle{
				DriverID:           driver.ID,
				VehicleType:        vehicleType,
				ModelVehicle:       modelVehicle,
				LicensePlate:       licensePlate,
				Seats:              seats,
				Description:        description,
				DrivingLicensePath: savePath,
				IsActive:           false,
			}
			if err := tx.Create(&vehicle).Error; err != nil {
				return errors.New("failed to create vehicle profile, license plate might already exist")
			}

			user.Role = "driver"
			return tx.Save(&user).Error
		})

		if err != nil {
			switch err.Error() {
			case "user not found":
				return c.Status(404).JSON(fiber.Map{"error": err.Error()})
			case "user is already a driver":
				return c.Status(409).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(500).JSON(fiber.Map{"error": err.Error()})
			}
		}

		var driverData models.Driver
		db.Preload("Vehicles").First(&driverData, "user_id = ?", userID)

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Driver application successful!",
			"role":    user.Role,
			"driver": fiber.Map{
				"id":       driverData.ID,
				"user_id":  driverData.UserID,
				"vehicles": driverData.Vehicles,
			},
		})
	}
}

// @Summary Add a new vehicle (with license image)
// @Description Add a new vehicle to driver profile and upload driving license image for that vehicle
// @Tags Driver
// @Accept multipart/form-data
// @Produce json
// @Param vehicle_type formData string true "Vehicle type (motorcycle, car, suv)"
// @Param model_vehicle formData string true "Model name"
// @Param license_plate formData string true "License plate"
// @Param seats formData int true "Number of seats"
// @Param description formData string false "Vehicle description"
// @Param driving_license formData file true "Driving license image"
// @Success 201 {object} models.DriverVehicleSwagger "Vehicle added successfully"
// @Failure 400 {object} map[string]string "Invalid input"
// @Failure 404 {object} map[string]string "Driver not found"
// @Router /driver/addVehicle [post]
func AddVehicle(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var driver models.Driver
		if err := db.First(&driver, "user_id = ?", userID).Error; err != nil {
			return c.Status(404).JSON(fiber.Map{"error": "Driver profile not found"})
		}

		var count int64
		db.Model(&models.DriverVehicle{}).Where("driver_id = ?", driver.ID).Count(&count)
		if count >= 3 {
			return c.Status(403).JSON(fiber.Map{"error": "You cannot add more than 3 vehicles"})
		}

		vehicleType := c.FormValue("vehicle_type")
		modelVehicle := c.FormValue("model_vehicle")
		licensePlate := c.FormValue("license_plate")
		seatsStr := c.FormValue("seats")
		description := c.FormValue("description")
		seats, _ := strconv.Atoi(seatsStr)

		file, err := c.FormFile("driving_license")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Driving license image is required"})
		}

		var existingVehicle models.DriverVehicle
		err = db.Where("driver_id = ? AND LOWER(license_plate) = LOWER(?)", driver.ID, licensePlate).
			First(&existingVehicle).Error

		if err == nil {
			return c.Status(400).JSON(fiber.Map{"error": "This license plate is already added"})
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to check existing vehicles"})
		}

		ext := strings.ToLower(filepath.Ext(file.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid file type, only JPG/PNG allowed"})
		}

		fileName := fmt.Sprintf("driver_%d_vehicle_%d_%d%s", driver.ID, time.Now().UnixNano(), rand.Intn(1000), ext)
		savePath := filepath.Join("uploads", "licenses", fileName)
		os.MkdirAll(filepath.Dir(savePath), 0755)
		if err := c.SaveFile(file, savePath); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to save license image"})
		}

		newVehicle := models.DriverVehicle{
			DriverID:           driver.ID,
			VehicleType:        vehicleType,
			ModelVehicle:       modelVehicle,
			LicensePlate:       licensePlate,
			Seats:              seats,
			Description:        description,
			DrivingLicensePath: savePath,
			IsActive:           false,
		}

		if err := db.Create(&newVehicle).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Failed to save new vehicle"})
		}

		return c.Status(201).JSON(fiber.Map{
			"message": "Vehicle added successfully!",
			"vehicle": newVehicle,
		})
	}
}

// GetMyVehicles godoc
// @Summary      Get all vehicles of the current driver
// @Description  Retrieve all vehicles registered by the current driver. Can filter by vehicle type (e.g. car, motorcycle).
// @Tags         Driver
// @Accept       json
// @Produce      json
// @Param        vehicle_type query string false "Filter by vehicle type (motorcycle, car, suv)"
// @Success      200 {array} models.DriverVehicleSwagger "List of vehicles"
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      404 {object} map[string]string "Driver not found"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /driver/vehicles [get]
func GetMyVehicles(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		vehicleType := c.Query("vehicle_type") // optional filter

		var driver models.Driver
		if err := db.First(&driver, "user_id = ?", userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Driver profile not found"})
		}

		query := db.Where("driver_id = ?", driver.ID)
		if vehicleType != "" {
			query = query.Where("vehicle_type = ?", vehicleType)
		}

		var vehicles []models.DriverVehicle
		if err := query.Find(&vehicles).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch vehicles"})
		}

		result := make([]models.DriverVehicleSwagger, len(vehicles))
		for i, v := range vehicles {
			result[i] = models.DriverVehicleSwagger{
				ID:                 v.ID,
				DriverID:           v.DriverID,
				VehicleType:        v.VehicleType,
				ModelVehicle:       v.ModelVehicle,
				LicensePlate:       v.LicensePlate,
				Seats:              v.Seats,
				Description:        v.Description,
				DrivingLicensePath: v.DrivingLicensePath,
				IsActive:           v.IsActive,
			}
		}

		return c.JSON(result)
	}
}

// DeleteVehicle godoc
// @Summary      Delete a vehicle from the driver profile
// @Description  Allows the current driver to delete one of their registered vehicles
// @Tags         Driver
// @Param        id path int true "Vehicle ID"
// @Success      200 {object} map[string]string "Vehicle deleted successfully"
// @Failure      400 {object} map[string]string "Invalid vehicle ID"
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      403 {object} map[string]string "You can only delete your own vehicle"
// @Failure      404 {object} map[string]string "Vehicle not found"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /driver/vehicles/{id} [delete]
func DeleteVehicle(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		vehicleID, err := c.ParamsInt("id")
		if err != nil || vehicleID <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid vehicle ID"})
		}

		var driver models.Driver
		if err := db.First(&driver, "user_id = ?", userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Driver profile not found"})
		}

		var vehicle models.DriverVehicle
		if err := db.First(&vehicle, vehicleID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Vehicle not found"})
		}

		if vehicle.DriverID != driver.ID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "You can only delete your own vehicle"})
		}

		if vehicle.DrivingLicensePath != "" {
			_ = os.Remove(vehicle.DrivingLicensePath)
		}

		if err := db.Delete(&vehicle).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete vehicle"})
		}

		return c.JSON(fiber.Map{
			"message": fmt.Sprintf("Vehicle ID %d deleted successfully", vehicleID),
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
			Preload("Path.Locations").
			Preload("Reservations").
			Where("driver_id = ? AND status IN ?", userID, []string{"completed", "cancelled"}).
			Order("scheduled_start_time desc").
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

			var pathLocations []dto.PathLocationResponse
			for _, loc := range trip.Path.Locations {
				pathLocations = append(pathLocations, dto.PathLocationResponse{
					Name: loc.Name,
					Lat:  loc.Lat,
					Lng:  loc.Lng,
				})
			}

			resp := dto.DriverTripResponse{
				TripID:        trip.ID,
				Status:        trip.Status,
				PathLocations: pathLocations,
				Capacity:      trip.Capacity,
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

// @Summary      Get Bank Account
// @Description  Retrieves the linked bank account information of the authenticated driver
// @Tags         Driver
// @Produce      json
// @Success      200 {object} map[string]string "Bank account information retrieved successfully"
// @Failure      403 {object} map[string]string "Access denied: not a driver"
// @Failure      404 {object} map[string]string "User or driver not found"
// @Router       /driver/bank-account [get]
func GetBankAccount(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}

		if user.Role != "driver" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Access denied: not a driver",
			})
		}

		var driver models.Driver
		if err := db.Where("user_id = ?", userID).First(&driver).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"error": "Driver not found",
				})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to fetch driver",
			})
		}

		if driver.BankAccountNumber == "" {
			return c.JSON(fiber.Map{
				"bank_account_name":   "",
				"bank_account_number": "",
				"bank_name":           "",
				"bank_code":           "",
				"message":             "No bank account linked yet",
			})
		}

		return c.JSON(fiber.Map{
			"bank_account_name":   driver.BankAccountName,
			"bank_account_number": driver.BankAccountNumber,
			"bank_name":           driver.BankName,
			"bank_code":           driver.BankCode,
		})
	}
}
