package models

import (
	"time"
	"gorm.io/gorm"
)

type DailyPackage struct {
	gorm.Model
	DriverID       uint      `json:"driver_id"`
	VehicleID      uint      `json:"vehicle_id"`
	PathID         uint      `json:"path_id"`
	
	PackageDate    time.Time `gorm:"index" json:"package_date"` // วันที่ของทริปนี้
	DepartureTime  string    `json:"departure_time"` // "HH:MM"
	PricePerSeat   float64   `json:"price_per_seat"`
	OriginalSeats  int       `json:"original_seats"`
	AvailableSeats int       `json:"available_seats"`
	
	Status         string    `json:"status"` // "open_for_booking", "full", "in_progress", "completed", "cancelled"

	Driver         Driver        `gorm:"foreignKey:DriverID"`
	Vehicle        DriverVehicle `gorm:"foreignKey:VehicleID"`
	Path           Path          `gorm:"foreignKey:PathID"`
	Reservations   []Reservation `gorm:"foreignKey:DailyPackageID"` // ผู้โดยสารที่จองเข้ามา
}