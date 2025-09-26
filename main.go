package main

import (
	"fmt"
	"log"
	"os"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/joho/godotenv"

	database "Softdev_Backend/Database"
	Router "Softdev_Backend/Router"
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

	// Connect to database
	db := database.Connection()
	database.Migrate(db)

	// Connect to Redis
	redisClient := database.ConnectRedis()
	defer database.CloseRedis(redisClient)

	database.SeedLocations(db)

	// Set up routes
	app := Router.Route(db, cld, redisClient)

	log.Fatal(app.Listen(":5000"))
}
