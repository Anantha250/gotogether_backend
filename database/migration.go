package database

import (
	Models "Softdev_Backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
    if err := db.AutoMigrate(
        &Models.User{},
        &Models.Driver{},
        &Models.Trip{},
    ); err != nil {
        panic("Failed to migrate database (parents): " + err.Error())
    }

    db.Exec(`
        DELETE FROM reports
        WHERE trip_id IS NOT NULL
          AND trip_id NOT IN (SELECT id FROM trips);
    `)

    if err := db.AutoMigrate(
        &Models.Report{},
        &Models.Transaction{},
        &Models.DriverVehicle{},
        &Models.Location{},
        &Models.Path{},
        &Models.Reservation{},
        &Models.EmergencyTripRequest{},
        &Models.Review{},
        &Models.InstantTripRequest{},
        &Models.Notification{},
    ); err != nil {
        panic("Failed to migrate database (children): " + err.Error())
    }
}
