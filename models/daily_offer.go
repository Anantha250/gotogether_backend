package models

import (
	"time"
	"gorm.io/gorm"
)

type DriverOffer struct {
	gorm.Model
	DriverID       uint      `json:"driver_id"`
	VehicleID      uint      `json:"vehicle_id"`
	PathID         uint      `json:"path_id"`
	OfferDate      time.Time `gorm:"index" json:"offer_date"`
	DepartureTime  string    `json:"departure_time"` // "HH:MM"
	PricePerSeat   float64   `json:"price_per_seat"`
	OriginalSeats  int       `json:"original_seats"`
	AvailableSeats int       `json:"available_seats"`
	Status         string    `json:"status"` // "open", "full", "cancelled"

	Driver  Driver        `gorm:"foreignKey:DriverID"`
	Vehicle DriverVehicle `gorm:"foreignKey:VehicleID"`
	Path    Path          `gorm:"foreignKey:PathID"`
}