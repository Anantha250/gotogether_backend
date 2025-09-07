package models

import "gorm.io/gorm"

type Trip struct {
    gorm.Model
    PassengerID  uint    `json:"passenger_id"`
	Passenger   User    `gorm:"foreignKey:PassengerID"`
    DriverID uint    `json:"driver_id"`
	Driver   User    `gorm:"foreignKey:DriverID"`
    Amount   float64 `json:"amount"`
    Status   string  `json:"status"`

    // เพิ่มทีหลัง
    // StartLat   float64 `json:"start_lat"`
    // StartLng   float64 `json:"start_lng"`
    // EndLat     float64 `json:"end_lat"`
    // EndLng     float64 `json:"end_lng"`
    // DistanceKm float64 `json:"distance_km"`
    // Duration   int     `json:"duration_sec"` // เวลาประมาณเป็นวินาที
}
