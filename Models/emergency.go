package models

import (
	"gorm.io/gorm"
	"time"
)

type EmergencyTripRequest struct {
	gorm.Model
	PassengerID    uint    `json:"passenger_id"`
	Passenger      User    `gorm:"foreignKey:PassengerID"`

	OriginalTripID *uint   `json:"original_trip_id"`
	OriginalTrip   Trip    `gorm:"foreignKey:OriginalTripID"`

	StartLocation  LatLng  `gorm:"embedded;embeddedPrefix:start_"` 
	EndLocation    LatLng  `gorm:"embedded;embeddedPrefix:end_"` 

	Amount         float64   `json:"amount"`   
	Status         string    `json:"status"`        
	RequestedTime  time.Time `json:"requested_time"` 
	ExpiresAt      time.Time `json:"expires_at"`   

	AssignedDriverID *uint   `json:"assigned_driver_id"` 
	AssignedDriver   User    `gorm:"foreignKey:AssignedDriverID"`
}


type LatLng struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}