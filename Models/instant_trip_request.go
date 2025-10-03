package models

import (
	"time"
	"gorm.io/gorm"
)

type InstantTripRequest struct {
	gorm.Model
	PassengerID       uint      `json:"passenger_id"`
	PickupLocationID  uint      `json:"pickup_location_id"`
	DropoffLocationID uint      `json:"dropoff_location_id"`
	VehicleType       string    `json:"vehicle_type"` // "motorcycle" or "car"
	Price             float64   `json:"price"`       
	
	Status            string    `gorm:"index;default:'pending'" json:"status"`
	ExpiryTime        time.Time `gorm:"index" json:"expiry_time"`

	AcceptedDriverID  *uint     `json:"accepted_driver_id,omitempty"`
	ResultingTripID   *uint     `json:"resulting_trip_id,omitempty"`

	Passenger       User     `gorm:"foreignKey:PassengerID"`
	PickupLocation  Location `gorm:"foreignKey:PickupLocationID"`
	DropoffLocation Location `gorm:"foreignKey:DropoffLocationID"`
}

type InstantTripRequestSwagger struct {
    ID               uint              `json:"id"`
    PassengerID      uint              `json:"passenger_id"`
    PickupLocationID uint              `json:"pickup_location_id"`
    DropoffLocationID uint             `json:"dropoff_location_id"`
    VehicleType      string            `json:"vehicle_type"`
    Price            float64           `json:"price"`
    Status           string            `json:"status"`
    ExpiryTime       time.Time         `json:"expiry_time"`
    AcceptedDriverID *uint             `json:"accepted_driver_id,omitempty"`
    ResultingTripID  *uint             `json:"resulting_trip_id,omitempty"`

    Passenger       UserSwagger       `json:"passenger"`
    PickupLocation  LocationSwagger   `json:"pickup_location"`
    DropoffLocation LocationSwagger   `json:"dropoff_location"`
}
