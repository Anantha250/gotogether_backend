package Router

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"gorm.io/gorm"

	Controller "Softdev_Backend/Controllers"
	Middleware "Softdev_Backend/Middleware"
)

func Route(db *gorm.DB) *fiber.App {
	app := fiber.New()

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173",
		AllowMethods:     "GET,POST,PUT,DELETE",
		AllowHeaders:     "Authorization ,Content-Type",
		AllowCredentials: true,
		// ExposeHeaders: "Content-Length",
		// MaxAge:       300,
	}))

	app.Get("/", Controller.Index)

	app.Get("/info", Controller.Info)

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

	return app
}
