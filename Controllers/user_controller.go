package controllers

import (
	"os"
	"time"

	Model "Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

type RegisterRequestSwagger struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Name            string `json:"name"`
}

type LoginRequestSwagger struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// @Summary      Register a new user
// @Description  Allows a new user to register with KMITL email
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body RegisterRequestSwagger true "Register Body"
// @Success      201 {object} map[string]string "User registered successfully"
// @Failure      400 {object} ErrorResponse "Invalid input"
// @Failure      409 {object} ErrorResponse "Email already exists"
// @Router       /User/register [post]
func Register(c *fiber.Ctx, db *gorm.DB) error {
	req := &Model.RegisterRequest{}
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: "Invalid request payload"})
	}

	if req.Email == "" || req.Password == "" || req.Name == "" {
		return c.Status(400).JSON(ErrorResponse{Message: "All fields are required"})
	}

	if len(req.Email) != 20 || req.Email[8:] != "@kmitl.ac.th" {
		return c.Status(400).JSON(ErrorResponse{Message: "Email invalid, must be KMITL email"})
	}

	if req.Password != req.ConfirmPassword {
		return c.Status(400).JSON(ErrorResponse{Message: "Passwords do not match"})
	}

	err := CreateUser(db, &Model.User{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Role:     Model.RoleUser,
	})

	if err != nil {
		if err == gorm.ErrDuplicatedKey {
			return c.Status(409).JSON(ErrorResponse{Message: "Email already exists"})
		}
		return c.Status(500).JSON(ErrorResponse{Message: err.Error()})
	}

	return c.Status(201).JSON(fiber.Map{"message": "User registered successfully"})
}

// @Summary      Login user
// @Description  Authenticate user and return JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body body LoginRequestSwagger true "Login Body"
// @Success      200 {object} map[string]string "User logged in successfully"
// @Failure      400 {object} ErrorResponse "Invalid request payload"
// @Failure      401 {object} ErrorResponse "Invalid email or password"
// @Router       /User/login [post]
func Login(c *fiber.Ctx, db *gorm.DB) error {
	user := &Model.User{}
	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(ErrorResponse{Message: "Invalid request payload"})
	}

	selected_user := &Model.User{}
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
		HTTPOnly: true,
		Expires:  time.Now().Add(time.Hour * 24),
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

	selected_user := &Model.User{}
	if err := db.Where("id = ?", user_id).First(selected_user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(ErrorResponse{Message: "User not found"})
		}
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return c.JSON(fiber.Map{
		"id":      selected_user.ID,
		"name":    selected_user.Name,
		"email":   selected_user.Email,
		"balance": selected_user.Balance,
		"role":    selected_user.Role,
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

func CreateUser(db *gorm.DB, user *Model.User) error {
	password_hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(password_hashed)
	return db.Create(user).Error
}

func GetUserByID(db *gorm.DB, id uint) (*Model.User, error) {
	var user Model.User
	if err := db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
