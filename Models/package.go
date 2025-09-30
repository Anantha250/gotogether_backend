package models

import (
	"gorm.io/gorm"
)

type TripPackage struct {
	gorm.Model
	PassengerID         uint      `json:"passenger_id"`
	PickupLocationID    uint      `json:"pickup_location_id"`
	DropoffLocationID   uint      `json:"dropoff_location_id"`
	VehicleTypePreference string  `json:"vehicle_type_preference"` // "motorcycle" or "car"
	ScheduledTime       string    `json:"scheduled_time"` // "HH:MM" e.g., "08:30"
	TotalPrice          float64   `json:"total_price"`
	Status              string    `json:"status"` // e.g., "active", "cancelled"

	Passenger         User          `gorm:"foreignKey:PassengerID"`
	PickupLocation    Location      `gorm:"foreignKey:PickupLocationID"`
	DropoffLocation   Location      `gorm:"foreignKey:DropoffLocationID"`
	
	Costumer        User     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:CostumerID;"`
	PrickupLocation Location `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:PrickupLocationID;"`
	DropoffLocation Location `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:DropoffLocationID;"`
}
