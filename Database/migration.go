package database

import (
	Models "Softdev_Backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	if err := db.AutoMigrate(&Models.User{},
		&Models.Driver{},
		&Models.Transaction{},
		&Models.Trip{},
		&Models.Report{},
		&Models.DriverVehicle{},
		&Models.Location{},
		&Models.Path{},
		&Models.PathLocation{},
		&Models.Reservation{},
		&Models.EmergencyTripRequest{},
		&Models.Review{},
		&Models.PassengerPackage{},
		&Models.DriverPackage{},
	); err != nil {
		panic("Failed to migrate database: " + err.Error())
	}
}
