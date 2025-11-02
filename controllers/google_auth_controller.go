package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"Softdev_Backend/config"
	"Softdev_Backend/middleware"
	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func GoogleLogin(c *fiber.Ctx) error {
	url := config.GetGoogleOauthConfig().AuthCodeURL("random-state", oauth2.AccessTypeOffline)
	fmt.Println("DEBUG GOOGLE LOGIN URL:", url)
	return c.Redirect(url, fiber.StatusTemporaryRedirect)
}


func GoogleCallback(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := context.Background()
		code := c.Query("code")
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
			if user.Name == "" {
				user.Name = userData["name"].(string)
				models.UpdateUser(db, user)
			}
		}

		jwtToken, _ := middleware.GenerateToken(int(user.ID))

		c.Cookie(&fiber.Cookie{
			Name:     "AuthToken",
			Value:    jwtToken,
			Path:     "/",
			Expires:  time.Now().Add(24 * time.Hour),
			HTTPOnly: false,
			SameSite: "Lax",
            Secure:   false,
		})

		return c.Redirect("http://localhost:5173/", fiber.StatusTemporaryRedirect)
	}
}
