package Middleware

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

// GenerateToken สร้าง JWT สำหรับ userID
func GenerateToken(userID int) (string, error) {
	jwtKey := []byte(os.Getenv("SECRET_KEY"))

	type CustomClaims struct {
		UserID int `json:"user_id"`
		jwt.RegisteredClaims
	}

	claims := &CustomClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(jwtKey)
	return signed, err
}

// JWT_Handler ตรวจสอบ JWT จาก Cookie
func JWT_Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cookie := c.Cookies("AuthToken")
		if cookie == "" {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		jwtKey := []byte(os.Getenv("SECRET_KEY"))

		token, err := jwt.Parse(cookie, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return jwtKey, nil
		})
		if err != nil {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		if !token.Valid {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		exp, ok := claims["exp"].(float64)
		if !ok {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		if int64(exp) < time.Now().Unix() {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		if uid, ok := claims["user_id"].(float64); ok {
			c.Locals("user_id", uint(uid))
		} else {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		return c.Next()
	}
}

// ล้าง cookie AuthToken
func clear_cookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:    "AuthToken",
		Value:   "",
		Expires: time.Now().Add(-time.Hour),
	})
}
