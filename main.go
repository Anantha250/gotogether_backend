package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"

	database "Softdev_Backend/Database"
	Router "Softdev_Backend/Router"
)

func main() {
	godotenv.Load()
	fmt.Println("Starting server...")

	// Connect to database
	db := database.Connection()
	database.Migrate(db)

	// Connect to Redis
	redisClient := database.ConnectRedis()
	defer database.CloseRedis(redisClient)

	// Set up routes
	app := Router.Route(db)

	log.Fatal(app.Listen(":5000"))
}
