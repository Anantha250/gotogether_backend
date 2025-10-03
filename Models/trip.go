package models

import (
	"time"

	"gorm.io/gorm"
)

type Trip struct {
	gorm.Model
	PassengerID *uint `json:"passenger_id"`
	Passenger   User  `gorm:"foreignKey:PassengerID"`

	DriverID uint `json:"driver_id"`
	Driver   User `gorm:"foreignKey:DriverID"`

	PathID uint `json:"path_id"`
	Path   Path `gorm:"foreignKey:PathID"`

	//add
	DriverVehicleID uint          `json:"driverVehicle_ID"`
	DriverVehicle   DriverVehicle `gorm:"foreignKey:DriverVehicleID"`

	Amount   float64 `json:"amount"`
	Status   string  `json:"status"`
	CarType  string  `json:"car_type"`
	Capacity int     `json:"capacity"`

	DistanceKm  float64 `json:"distance_km"`
	DurationSec int     `json:"duration_sec"`

	ScheduledStartTime time.Time `json:"scheduled_start_time"`

    Reservations []Reservation `gorm:"foreignKey:TripID"`
}

type TripSwagger struct {
    ID                uint                  `json:"id"`
    Passenger         UserSwagger           `json:"passenger"`
    Driver            UserSwagger           `json:"driver"`
    Path              PathSwagger           `json:"path"`
    DriverVehicle     DriverVehicleSwagger  `json:"driver_vehicle"`
    Amount            float64               `json:"amount"`
    Status            string                `json:"status"`
    CarType           string                `json:"car_type"`
    Capacity          int                   `json:"capacity"`
    DistanceKm        float64               `json:"distance_km"`
    DurationSec       int                   `json:"duration_sec"`
    ScheduledStartTime time.Time            `json:"scheduled_start_time"`
    Reservations      []ReservationSwagger  `json:"reservations"`
}