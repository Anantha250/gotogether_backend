package models

import (
	"time"

	"gorm.io/gorm"
)

type DriverOffer struct {
	gorm.Model
	DriverID       uint      `json:"driver_id"`
	PathID         uint      `json:"path_id"`
	VehicleID      uint      `json:"vehicle_id"`
	PricePerSeat   float32   `json:"price_per_seat"`
	OriginalSeats  int       `gorm:"type:smallint" json:"original_seats"`
	AvailableSeats int       `gorm:"type:smallint" json:"available_seats"`
	Dates          DayArray  `gorm:"type:smallint[]" json:"dates"`
	Time           DailyTime `gorm:"type:time without time zone" json:"time"`
	Status         bool      `json:"status"` // e.g., "active", "cancelled"
	ExpiresAt      time.Time `gorm:"type:timestamp without time zone" json:"expires_at"`

	Driver  User          `gorm:"foreignKey:DriverID"`
	Vehicle DriverVehicle `gorm:"foreignKey:VehicleID"`
	Path    Path          `gorm:"foreignKey:PathID"`
}

// type DriverOffer struct {
// 	gorm.Model
// 	DriverID       uint      `json:"driver_id"`
// 	VehicleID      uint      `json:"vehicle_id"`
// 	PathID         uint      `json:"path_id"`
// 	OfferDate      time.Time `gorm:"index" json:"offer_date"`
// 	DepartureTime  string    `json:"departure_time"` // "HH:MM"
// 	PricePerSeat   float64   `json:"price_per_seat"`
// 	OriginalSeats  int       `json:"original_seats"`
// 	AvailableSeats int       `json:"available_seats"`
// 	Status         string    `json:"status"` // "open", "full", "cancelled"

// 	Driver  Driver        `gorm:"foreignKey:DriverID"`
// 	Vehicle DriverVehicle `gorm:"foreignKey:VehicleID"`
// 	Path    Path          `gorm:"foreignKey:PathID"`
// }
