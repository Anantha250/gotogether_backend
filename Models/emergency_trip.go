package models

import (
	"time"
	"gorm.io/gorm"
)

type EmergencyTripRequest struct {
	gorm.Model
	PassengerID     uint      `json:"passenger_id"`
	Passenger       User      `gorm:"foreignKey:PassengerID" json:"passenger"`
	OriginalTripID  uint      `json:"original_trip_id"`

	OriginLat       float64   `json:"origin_lat"`
	OriginLng       float64   `json:"origin_lng"`
	DestLat         float64   `json:"dest_lat"`
	DestLng         float64   `json:"dest_lng"`
	Amount          float64   `json:"amount"`
	Seats           int       `json:"seats"`

	// Status: searching_active, searching_historical, matched, expired, cancelled_by_passenger
	Status          string    `gorm:"index;default:'searching_active'" json:"status"`
	ExpiryTime      time.Time `gorm:"index" json:"expiry_time"`

	MatchedDriverID *uint     `json:"matched_driver_id,omitempty"`
	MatchedTripID   *uint     `json:"matched_trip_id,omitempty"`
}