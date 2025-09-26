package Controller

import (
	"fmt"
	"os"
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

type UpdateProfileInput struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Gender string `json:"gender"`
}

// //////////////////////////////////////////////////////////////////////////////
func Register(c *fiber.Ctx, db *gorm.DB) error {
	req := &models.RegisterRequest{}
	if err := c.BodyParser(req); err != nil {
		return err
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		return c.Status(400).JSON(fiber.Map{"error": "All fields are required"})
	}

	if len(req.Email) != 20 || req.Email[8:] != "@kmitl.ac.th" {
		return c.Status(400).JSON(fiber.Map{"error": "email Invalid, Must be a KMITL email"})
	}

	if req.Password != req.ConfirmPassword {
		return c.Status(400).JSON(fiber.Map{"error": "Passwords do not match"})
	}

	// Here you can add the user to your database
	err := CreateUser(db, &models.User{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Role:     models.RoleUser,
	})

	if err != nil {
		// check if error is duplicate email
		if err == gorm.ErrDuplicatedKey {
			return c.Status(409).JSON(fiber.Map{"error": "Email already exists"})
		}
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "User registered successfully"})
}

func Login(c *fiber.Ctx, db *gorm.DB) error {
	user := &models.User{}
	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	selected_user := &models.User{}
	if err := db.Where("email = ?", user.Email).First(selected_user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
		}
		fmt.Println(err.Error())
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(selected_user.Password), []byte(user.Password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}
	// create and insert jwt to response message as cookie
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
		Name:  "AuthToken",
		Value: tokenString,
		// Set other cookie options as needed
		HTTPOnly: true,
		Expires:  time.Now().Add(time.Hour * 24),
	})
	return c.JSON(fiber.Map{"user": selected_user.Name + " logged in successfully", "token": tokenString})
}

func Profile(c *fiber.Ctx, db *gorm.DB) error {
	user_id := c.Locals("user_id").(uint)

	selected_user := &models.User{}
	if err := db.Where("id = ?", user_id).First(selected_user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	return c.JSON(fiber.Map{"name": selected_user.Name,
		"email":           selected_user.Email,
		"id":              selected_user.ID,
		"balance":         selected_user.Balance,
		"role":            selected_user.Role,
		"profile_picture": selected_user.ProfilePicture,
	})
}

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

// front เลือกส่ง trip id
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

// อัปโหลดรูปไป Cloudinary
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

func GetPassengerTripHistory(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var user models.User
		if err := db.First(&user, userID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
		}

		var reservations []models.Reservation
		if err := db.
			Preload("Trip.Path").
			Preload("Trip.Driver").
			Preload("Trip.DriverVehicles").
			Where("passenger_id = ?", userID).
			Order("created_at desc").
			Find(&reservations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch passenger trip history"})
		}

		var response []dto.PassengerTripResponse

		for _, res := range reservations {
			trip := res.Trip

			// Map driver vehicle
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

			// ดึงรีวิวของ trip จาก review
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

			resp := dto.PassengerTripResponse{
				TripID:   trip.ID,
				Status:   trip.Status,
				PathName: trip.Path.Name,
				Capacity: trip.Capacity,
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
