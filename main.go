package main

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"

	Controller "Softdev_Backend/Controllers"
	database "Softdev_Backend/Database"
	Middleware "Softdev_Backend/Middleware"
)

func main() {
	godotenv.Load()
	fmt.Println("Starting server...")
	db := database.Connection()
	database.Migrate(db)
	router := fiber.New()
	router.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173",
		AllowMethods:     "GET,POST,PUT,DELETE",
		AllowHeaders:     "Authorization ,Content-Type",
		AllowCredentials: true,
		// ExposeHeaders: "Content-Length",
		// MaxAge:       300,
	}))

	router.Get("/", Controller.Index)

	router.Get("/info", Controller.Info)

	router.Post("/User/register", func(c *fiber.Ctx) error {
		return Controller.Register(c, db)
	})

	router.Post("/User/login", func(c *fiber.Ctx) error {
		return Controller.Login(c, db)
	})

	router.Get("/User/profile", Middleware.JWT_Handler(), func(c *fiber.Ctx) error {
		return Controller.Profile(c, db)
	})

	router.Post("/User/logout", Controller.Logout)

	log.Fatal(router.Listen(":5000"))
}
