package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"

	Controller "Softdev_Backend/Controllers"
	database "Softdev_Backend/Database"
	Middleware "Softdev_Backend/Middleware"
)

func main() {
	// โหลด .env
	godotenv.Load()

	fmt.Println("ClientID:", os.Getenv("GOOGLE_CLIENT_ID"))
	fmt.Println("RedirectURL:", os.Getenv("GOOGLE_REDIRECT_URL"))
	fmt.Println("Starting server...")

	// เชื่อม DB
	db := database.Connection()
	database.Migrate(db)

	// สร้าง Fiber app
	app := fiber.New()

	// CORS สำหรับ frontend Vite
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173",
		AllowMethods:     "GET,POST,PUT,DELETE",
		AllowHeaders:     "Authorization, Content-Type",
		AllowCredentials: true,
	}))

	// Routes ปกติ
	app.Get("/", Controller.Index)
	app.Get("/info", Controller.Info)

	// User API
	app.Post("/User/register", func(c *fiber.Ctx) error {
		return Controller.Register(c, db)
	})
	app.Post("/User/login", func(c *fiber.Ctx) error {
		return Controller.Login(c, db)
	})
	app.Get("/User/profile", Middleware.JWT_Handler(), func(c *fiber.Ctx) error {
		return Controller.Profile(c, db)
	})
	app.Post("/User/logout", Controller.Logout)

	app.Get("/auth/google/login", Controller.GoogleLogin)
	app.Get("/auth/google/callback", Controller.GoogleCallback(db))

	app.Get("/api/profile", Middleware.JWT_Handler(), func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		user, err := Controller.GetUserByID(db, userID)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
		}
		return c.JSON(fiber.Map{
			"id":    user.ID,
			"email": user.Email,
			"name":  user.Name,
		})
	})

	log.Fatal(app.Listen(":5000"))
}
