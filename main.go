package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"

	database "Softdev_Backend/Database"
	Router "Softdev_Backend/Router"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file:", err)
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
	app := Router.Route(db, redisClient)

	log.Fatal(app.Listen(":5000"))
}
