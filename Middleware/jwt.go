package Middleware

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)


func JWT_Handler() fiber.Handler {
	return func(c *fiber.Ctx) error {
		cookie := c.Cookies("AuthToken")
		if cookie == "" {
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		// Validate the token here
		var secret_key = os.Getenv("SECRET_KEY")
		token, err := jwt.Parse(cookie, func(token *jwt.Token) (any, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fiber.NewError(fiber.StatusUnauthorized, "Invalid signing method")
			}
			return []byte(secret_key), nil
		})
		if err != nil || !token.Valid {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		exp, ok := claims["exp"].(float64)
		if !ok || int64(exp) < time.Now().Unix() {
			clear_cookie(c)
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		// Store user information in context
		c.Locals("claims", claims)
		c.Locals("user_id", uint(claims["user_id"].(float64)))
		return c.Next()
	}
}

func clear_cookie(c *fiber.Ctx) {
	c.Cookie(&fiber.Cookie{
		Name:    "AuthToken",
		Value:   "",
		Expires: time.Now().Add(-time.Hour),
	})
}
