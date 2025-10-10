package dto

import (
	"Softdev_Backend/models"
)

type PassengerPackageResponse struct {
	ID                uint             `json:"id"`
	PassengerID       uint             `json:"passenger_id"`
	Price             float64          `json:"price"`
	PickupLocationID  uint             `json:"pickup_location_id"`
	DropoffLocationID uint             `json:"dropoff_location_id"`
	Dates             models.DayArray  `gorm:"type:smallint[]" json:"dates"`
	Time              models.DailyTime `gorm:"type:time without time zone" json:"time"`
	Status            bool             `json:"status"` // e.g., "active", "cancelled"

	Passenger UserResponse `json:"user"`
}

type PathResponse struct {
	ID                uint               `json:"id"`
	LocationResponses []LocationResponse `json:"locations"`
}

type LocationResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
