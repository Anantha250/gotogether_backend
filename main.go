// @title           TestApi Group 23
// @version         1.0
// @description     This is the API for a ride-sharing application.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      129.150.62.182:8888
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and a JWT token.

package main

import (
	"fmt"
	"log"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/joho/godotenv"
	"github.com/robfig/cron/v3"

	database "Softdev_Backend/database"
	Router "Softdev_Backend/router"
	"Softdev_Backend/services"

	_ "Softdev_Backend/docs"

	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "gorm.io/gorm"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file:", err)
	}

	cld, err := cloudinary.NewFromParams(
		os.Getenv("CLOUDINARY_CLOUD_NAME"),
		os.Getenv("CLOUDINARY_API_KEY"),
		os.Getenv("CLOUDINARY_API_SECRET"),
	)
	if err != nil {
		log.Fatal("Cloudinary init failed:", err)
	}

	fmt.Println("Starting server...")

	db := database.Connection()
	database.Migrate(db)

	redisClient := database.ConnectRedis()
	defer database.CloseRedis(redisClient)

	database.SeedLocations(db)

	// Set up routes
	app := Router.Route(db, cld, redisClient)

	app.Static("/uploads", "./uploads")

	c := cron.New()

    c.AddFunc("0 0 * * *", func() { 
        fmt.Println("Running Daily Matcher Cron Job...")
        services.MatchDeclarativeTrips(db) 
    })

	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	log.Fatal(app.Listen("0.0.0.0:5000"))
}