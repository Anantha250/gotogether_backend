package controllers

import (
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"time"

	"Softdev_Backend/dto"
	"Softdev_Backend/models"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
)

func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const R = 6371 // รัศมีโลก (กิโลเมตร)
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLng := (lng2 - lng1) * math.Pi / 180.0
	lat1Rad := lat1 * math.Pi / 180.0
	lat2Rad := lat2 * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Sin(dLng/2)*math.Sin(dLng/2)*math.Cos(lat1Rad)*math.Cos(lat2Rad)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c // km
}

// @Summary      Register user
// @Description  Register a new user with optional profile picture
// @Tags         Auth
// @Accept       multipart/form-data
// @Produce      json
// @Param        name formData string true "User name"
// @Param        email formData string true "User email"
// @Param        password formData string true "User password"
// @Param        confirm_password formData string true "Confirm password"
// @Param        phone formData string true "Phone number"
// @Param        birthdate formData string true "Birthdate (YYYY-MM-DD)"
// @Param        gender formData string true "Gender (male/female/other)"
// @Param        profile_picture formData file false "Profile picture"
// @Success      201 {object} map[string]string "User registered successfully"
// @Failure      400 {object} ErrorResponse "Invalid request payload"
// @Failure      409 {object} ErrorResponse "Email already exists"
// @Router       /User/register [post]
func Register(db *gorm.DB, cld *cloudinary.Cloudinary) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := &models.RegisterRequest{}
		if err := c.BodyParser(req); err != nil {
			return c.Status(400).JSON(ErrorResponse{Message: "Invalid request payload"})
		}

		if req.Email == "" || req.Password == "" || req.Name == "" {
			return c.Status(400).JSON(ErrorResponse{Message: "All fields are required"})
		}

		if !strings.HasSuffix(req.Email, "@kmitl.ac.th") {
			return c.Status(400).JSON(ErrorResponse{Message: "Email invalid, must be KMITL email"})
		}

		if req.Password != req.ConfirmPassword {
			return c.Status(400).JSON(ErrorResponse{Message: "Passwords do not match"})
		}

		if len(req.Password) < 6 {
			return c.Status(400).JSON(ErrorResponse{Message: "Password must be at least 6 characters"})
		}

		if len(req.Phone) < 10 {
			return c.Status(400).JSON(ErrorResponse{Message: "Phone number must be at least 10 digits"})
		}

		if _, err := time.Parse("2006-01-02", req.Birthdate); err != nil {
			return c.Status(400).JSON(ErrorResponse{Message: "Invalid birthdate format, must be YYYY-MM-DD"})
		}

		if req.Gender != "male" && req.Gender != "female" && req.Gender != "other" {
			return c.Status(400).JSON(ErrorResponse{Message: "Gender must be male, female, or other"})
		}

		// Handle profile picture upload if provided
		var profilePictureURL string
		file, err := c.FormFile("profile_picture")
		if err == nil && file != nil {
			// File was provided, upload to Cloudinary
			f, err := file.Open()
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Message: "Failed to read profile picture"})
			}
			defer f.Close()

			// Upload to Cloudinary
			resp, err := cld.Upload.Upload(c.Context(), f, uploader.UploadParams{
				PublicID:  fmt.Sprintf("user_registration_%s_%d", req.Email, time.Now().Unix()),
				Folder:    "profile_pictures",
				Overwrite: api.Bool(true),
			})
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Message: "Failed to upload profile picture"})
			}
			profilePictureURL = resp.SecureURL
		}

		// Create user with profile picture URL
		err = CreateUser(db, &models.User{
			Email:          req.Email,
			Password:       req.Password,
			Name:           req.Name,
			Role:           models.RoleUser,
			Phone:          req.Phone,
			Birthdate:      req.Birthdate,
			Gender:         req.Gender,
			ProfilePicture: profilePictureURL,
		})

		if err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return c.Status(409).JSON(ErrorResponse{Message: "Email already exists"})
			}
			return c.Status(500).JSON(ErrorResponse{Message: err.Error()})
		}

		response := fiber.Map{
			"message": "User registered successfully",
		}
		if profilePictureURL != "" {
			response["profile_picture"] = profilePictureURL
		}

		return c.Status(201).JSON(response)
	}
}

// @Summary      Login User
// @Description  Authenticate user and return JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body models.LoginRequest true "Login Body"
// @Success      200 {object} models.UserSwagger "User logged in successfully"
// @Failure      400 {object} ErrorResponse "Invalid request payload"
// @Failure      401 {object} ErrorResponse "Invalid email or password"
// @Router       /User/login [post]
func Login(c *fiber.Ctx, db *gorm.DB) error {
	user := &models.User{}
	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: "Invalid request payload"})
	}

	selected_user := &models.User{}
	if err := db.Where("email = ?", user.Email).First(selected_user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(401).JSON(ErrorResponse{Message: "Invalid email or password"})
		}
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(selected_user.Password), []byte(user.Password)); err != nil {
		return c.Status(401).JSON(ErrorResponse{Message: "Invalid email or password"})
	}

	secret := os.Getenv("SECRET_KEY")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": selected_user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	c.Cookie(&fiber.Cookie{
		Name:     "AuthToken",
		Value:    tokenString,
		HTTPOnly: false,
		Secure:   false,
		SameSite: "Lax",
		Expires:  time.Now().Add(24 * time.Hour),
	})

	return c.JSON(fiber.Map{
		"user":  selected_user.Name + " logged in successfully",
		"token": tokenString,
	})
}

// @Summary      Get user profile
// @Description  Get current user profile based on JWT
// @Tags         Auth
// @Produce      json
// @Success 200 {object} models.UserSwagger "User profile"
// @Failure      404 {object} ErrorResponse "User not found"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Router       /User/profile [get]
func Profile(c *fiber.Ctx, db *gorm.DB) error {
	user_id := c.Locals("user_id").(uint)

	selected_user := &models.User{}
	if err := db.Where("id = ?", user_id).First(selected_user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(ErrorResponse{Message: "User not found"})
		}
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	return c.JSON(fiber.Map{"name": selected_user.Name,
		"email":           selected_user.Email,
		"id":              selected_user.ID,
		"balance":         selected_user.Balance,
		"role":            selected_user.Role,
		"profile_picture": selected_user.ProfilePicture,
		"gender":          selected_user.Gender,
		"phone":           selected_user.Phone,
	})
}

// @Summary      Logout user
// @Description  Logout by clearing AuthToken cookie
// @Tags         Auth
// @Produce      json
// @Success      200 {object} map[string]string "Logged out successfully"
// @Router       /User/logout [post]
func Logout(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:    "AuthToken",
		Value:   "",
		Expires: time.Now().Add(-time.Hour),
	})
	return c.JSON(fiber.Map{"message": "Logged out successfully"})
}

func CreateUser(db *gorm.DB, user *models.User) error {
	password_hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(password_hashed)
	return db.Create(user).Error
}

func GetUserByID(db *gorm.DB, id uint) (*models.User, error) {
	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// @Summary      Submit a report
// @Description  Allows an authenticated user to submit a report, optionally linking it to a trip.
// @Tags         Reports
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer Token"
// @Param        report_body body models.ReportRequestSwagger true "Report details"
// @Success      200 {object} map[string]interface{} "Report submitted successfully"
// @Failure      400 {object} map[string]string "Invalid request or detail is required"
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      500 {object} map[string]string "Could not submit report"
// @Router       /report [post]
func Report(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var body struct {
			Detail string `json:"detail"`
			TripID *uint  `json:"trip_id,omitempty"` // optional
		}
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
		}
		if body.Detail == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Detail is required"})
		}

		report := models.Report{
			ReporterUserID: userID, //คนที่รีพอร็ต
			Detail:         body.Detail,
			Status:         "pending",
			TripID:         body.TripID, // ใส่ค่าถ้ามี, nil ถ้าไม่ส่ง
		}

		if err := db.Create(&report).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error":  "Could not submit report",
				"detail": err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"message":          "Report submitted successfully",
			"reportID":         report.ID,
			"reporter_user_id": report.ReporterUserID,
			"trip_id":          report.TripID,
			"status":           report.Status,
			"detail":           report.Detail,
		})
	}
}

// @Summary      Update user profile
// @Description  Allows an authenticated user to update their name, phone, or gender.
// @Tags         User Profile
// @Accept       json
// @Produce      json
// @Param        Authorization header string true "Bearer Token"
// @Param        profile_data body models.UpdateProfileInput true "Fields to update"
// @Success 200 {object} models.UpdateProfileResponse "Profile updated successfully"
// @Failure 400 {object} ErrorResponse "Invalid request body or no fields to update"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "User not found"
// @Failure 500 {object} ErrorResponse "Failed to update profile"
// @Router       /user/profile/edit [patch]
func UpdateProfile(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(fiber.StatusNotFound).
					JSON(fiber.Map{"error": "User not found"})
			}
			return c.Status(fiber.StatusInternalServerError).
				JSON(fiber.Map{"error": "Database error"})
		}

		type UpdateProfileInput struct {
			Name   string `json:"name"`
			Phone  string `json:"phone"`
			Gender string `json:"gender"`
		}

		var input UpdateProfileInput
		if err := c.BodyParser(&input); err != nil {
			return c.Status(fiber.StatusBadRequest).
				JSON(fiber.Map{"error": "Invalid request body"})
		}

		updates := make(map[string]interface{})
		if input.Name != "" {
			updates["name"] = input.Name
		}
		if input.Phone != "" {
			updates["phone"] = input.Phone
		}
		if input.Gender != "" {
			updates["gender"] = input.Gender
		}

		if len(updates) == 0 {
			return c.Status(fiber.StatusBadRequest).
				JSON(fiber.Map{"error": "No fields to update"})
		}

		if err := db.Model(&user).Updates(updates).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).
				JSON(fiber.Map{"error": "Failed to update profile"})
		}

		return c.JSON(fiber.Map{
			"message": "Profile updated successfully",
			"user": fiber.Map{
				"id":     user.ID,
				"name":   user.Name,
				"phone":  user.Phone,
				"gender": user.Gender,
			},
		})
	}
}

// @Summary      Upload user profile picture
// @Description  Uploads a profile picture to Cloudinary and updates user's profile
// @Tags         User Profile
// @Accept       multipart/form-data
// @Produce      json
// @Param        profile_picture formData file true "Profile Picture"
// @Success      200 {object} map[string]interface{} "Profile picture updated successfully"
// @Failure      400 {object} ErrorResponse "Profile picture is required"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "User not found"
// @Failure      500 {object} ErrorResponse "Failed to upload/update profile picture"
// @Router       /user/profile/edit-picture [post]
// @Security     BearerAuth
func UploadProfilePictureCloudinary(db *gorm.DB, cld *cloudinary.Cloudinary) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
		}

		file, err := c.FormFile("profile_picture")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Profile picture is required"})
		}

		// เปิดไฟล์เป็น stream
		f, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read file"})
		}
		defer f.Close()

		// Upload to Cloudinary
		resp, err := cld.Upload.Upload(c.Context(), f, uploader.UploadParams{
			PublicID:  fmt.Sprintf("user_%d_%d", userID, time.Now().Unix()),
			Folder:    "profile_pictures",
			Overwrite: api.Bool(true),
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to upload to Cloudinary"})
		}

		// อัปเดต URL ใน DB
		user.ProfilePicture = resp.SecureURL
		if err := db.Save(&user).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update profile picture in DB"})
		}

		return c.JSON(fiber.Map{
			"message":         "Profile picture updated successfully",
			"profile_picture": resp.SecureURL,
		})
	}
}

// @Summary      Get passenger trip history
// @Description  Fetch all reservations and trips for the current passenger
// @Tags         Trips
// @Produce      json
// @Success      200 {object} map[string]interface{} "Passenger trip history fetched successfully"
// @Failure      404 {object} ErrorResponse "User not found"
// @Failure      500 {object} ErrorResponse "Failed to fetch trips"
// @Router       /User/history [get]
func GetPassengerTripHistory(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
		}

		var reservations []models.Reservation
		if err := db.
			Preload("Trip").
			Preload("Trip.Path.Locations").
			Preload("PickupLocation").
			Preload("DropoffLocation").
			Preload("Trip.Driver").
			Preload("Trip.DriverVehicle").
			Where("passenger_id = ? AND status IN ?", userID, []string{"completed", "cancelled", "cancelled_with_penalty"}).
			Order("boarding_time desc").
			Find(&reservations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch passenger trip history"})
		}

		var response []dto.PassengerTripResponse

		for _, res := range reservations {
			trip := res.Trip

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

			var review []models.Review
			if err := db.Where("trip_id = ? AND reviewer_user_id = ? AND score > 0", trip.ID, userID).
				Find(&review).Error; err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch reviews"})
			}

			var reviews []dto.ReviewResponse
			for _, r := range review {
				reviews = append(reviews, dto.ReviewResponse{
					Score:   r.Score,
					Comment: r.Detail,
				})
			}

			// คำนวณระยะทางเฉพาะผู้โดยสาร
			distance := haversine(
				res.PickupLocation.Lat, res.PickupLocation.Lng,
				res.DropoffLocation.Lat, res.DropoffLocation.Lng,
			)

			resp := dto.PassengerTripResponse{
				TripID: trip.ID,
				Status: trip.Status,
				PickupLocation: dto.PathLocationResponse{
					Name: res.PickupLocation.Name,
					Lat:  res.PickupLocation.Lat,
					Lng:  res.PickupLocation.Lng,
				},
				DropoffLocation: dto.PathLocationResponse{
					Name: res.DropoffLocation.Name,
					Lat:  res.DropoffLocation.Lat,
					Lng:  res.DropoffLocation.Lng,
				},
				DistanceKm: distance,
				Capacity:   trip.Capacity,
				Driver: dto.UserResponse{
					Name:           trip.Driver.Name,
					ProfilePicture: trip.Driver.ProfilePicture,
				},
				DriverVehicle: driverVehicle,
				Amount:        res.Amount,
				BoardingTime:  res.BoardingTime,
				DropoffTime:   res.DropoffTime,
				Reviews:       reviews,
			}

			response = append(response, resp)
		}

		return c.JSON(fiber.Map{
			"message": "Passenger trip history fetched successfully",
			"trips":   response,
		})
	}
}
