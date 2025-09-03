package Controller

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"Softdev_Backend/config"
	"Softdev_Backend/models"
	"Softdev_Backend/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GoogleLogin(c *fiber.Ctx) error {
	url := config.GetGoogleOauthConfig().AuthCodeURL("random-state", oauth2.AccessTypeOffline)
	return c.Redirect(url, fiber.StatusTemporaryRedirect)
}

func GoogleCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Code not found")
	}

	// ส่ง code กลับไป frontend
	redirectURL := "http://localhost:5173/login?code=" + code
	return c.Redirect(redirectURL, fiber.StatusTemporaryRedirect)
}

func GoogleExchange(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := context.Background()
		code := c.Query("code")
		if code == "" {
			return c.Status(fiber.StatusBadRequest).SendString("Code not found")
		}

		token, err := config.GetGoogleOauthConfig().Exchange(ctx, code)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to exchange token")
		}

		resp, err := http.Get("https://www.googleapis.com/oauth2/v2/userinfo?access_token=" + token.AccessToken)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString("Failed to get user info")
		}
		defer resp.Body.Close()

		var userData map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&userData)

		email := userData["email"].(string)
		if !strings.HasSuffix(email, "@kmitl.ac.th") {
			return c.Status(fiber.StatusUnauthorized).SendString("Email must be kmitl.ac.th")
		}

		user, err := models.FindUserByEmail(db, email)
		if err != nil {
			user, _ = models.CreateUser(db, email, userData["name"].(string))
		} else {
			user.Name = userData["name"].(string)
			models.UpdateUser(db, user)
		}
		jwtToken, _ := utils.GenerateToken(int(user.ID))

		c.Cookie(&fiber.Cookie{
			Name:     "AuthToken",
			Value:    jwtToken,
			Expires:  time.Now().Add(24 * time.Hour),
			HTTPOnly: true,
			SameSite: "Lax",
			Secure:   false,
		})

		return c.JSON(fiber.Map{
			"token": jwtToken,
			"user": fiber.Map{
				"id":    user.ID,
				"email": user.Email,
				"name":  user.Name,
			},
		})
	}
}
