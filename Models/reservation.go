package models

import (
	"time"

	"gorm.io/gorm"
)

type Reservation struct {
	gorm.Model
	TripID       uint    `json:"trip_id"`
	PassengerID  uint    `json:"passenger_id"`
	Seats        int     `json:"seats"`
	Status       string  `json:"status"`
	EscrowStatus string  `json:"escrow_status"` // "pending", "released_to_driver", "refunded"
	Amount       float64 `json:"amount"`

	BoardingTime *time.Time `json:"boarding_time"`
	DropoffTime  *time.Time `json:"dropoff_time"`

	Trip      Trip `gorm:"foreignKey:TripID"`
	Passenger User `gorm:"foreignKey:PassengerID"`
}
