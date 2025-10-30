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

	TripType string `json:"trip_type" gorm:"default:'normal'"`
}

type TripSwagger struct {
	ID                 uint                     `json:"id"`
	Driver             *UserSwagger             `json:"driver,omitempty"`
	Path               *PathSwagger             `json:"path,omitempty"`
	PathID            uint                     `json:"path_id"`
	DriverVehicle      *DriverVehicleSwagger    `json:"driver_vehicle,omitempty"`
	Amount             float64                  `json:"amount"`
	Status             string                   `json:"status"`
	CarType            string                   `json:"car_type"`
	Capacity           int                      `json:"capacity"`
	DistanceKm         float64                  `json:"distance_km"`
	DurationSec        int                      `json:"duration_sec"`
	ScheduledStartTime time.Time                `json:"scheduled_start_time"`
	Reservations       []ReservationSwagger     `json:"reservations,omitempty"`
	TripType           string                   `json:"trip_type"`
}

type FindAndJoinTrip struct {
	PickupLocationID  uint       `json:"pickup_location_id" example:"1"`
	DropoffLocationID uint       `json:"dropoff_location_id" example:"2"`
	SeatsRequired     int        `json:"seats_required" example:"1"`
	VehicleType       string     `json:"vehicle_type" example:"car"`
	DesiredDeparture  *time.Time `json:"desired_departure_time" example:"2025-10-11T18:45:00Z"`
}
