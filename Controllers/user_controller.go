package Controller

import (
	"fmt"
	"os"
	"time"

	Model "Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"gorm.io/gorm"
)

func Register(c *fiber.Ctx, db *gorm.DB) error {
	req := &Model.RegisterRequest{}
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
	err := CreateUser(db, &Model.User{
		Email:    req.Email,
		Password: req.Password,
		Name:     req.Name,
		Role:    Model.RoleUser,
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
	user := &Model.User{}
	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	selected_user := &Model.User{}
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

	selected_user := &Model.User{}
	if err := db.Where("id = ?", user_id).First(selected_user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.Status(404).JSON(fiber.Map{"error": "User not found"})
		}
		return c.SendStatus(fiber.StatusInternalServerError)
	}
	return c.JSON(fiber.Map{"name": selected_user.Name,
		"email": selected_user.Email,
		"id":    selected_user.ID,
		"balance": selected_user.Balance,
		"role": selected_user.Role,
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

// funcs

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
