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
	Status       string  `json:"status"` //in_progress , completed, confirmed, pending_driver_confirmation, cancelled, cancelled_with_penalty, rejected
	EscrowStatus string  `json:"escrow_status"` // "pending", "released_to_driver", "refunded"
	Amount       float64 `json:"amount"`
	Trip         Trip    `gorm:"foreignKey:TripID"`
	Passenger    User    `gorm:"foreignKey:PassengerID"`

	PickupLocationID  uint     `json:"pickup_location_id"`

    PickupLocation    Location `json:"pickup_location" gorm:"foreignKey:PickupLocationID"`


	DropoffLocationID uint     `json:"dropoff_location_id"`
	DropoffLocation   Location `gorm:"foreignKey:DropoffLocationID" json:"dropoff_location,omitempty"`

    DailyPackageID    *uint
	BoardingTime *time.Time `json:"boarding_time"`
	DropoffTime  *time.Time `json:"dropoff_time"`
}

type ReservationSwagger struct {
    ID                 uint            `json:"id"`
    TripID             uint            `json:"trip_id"`
    PassengerID        uint            `json:"passenger_id"`
    Seats              int             `json:"seats"`
    Status             string          `json:"status"`
    EscrowStatus       string          `json:"escrow_status"`
    Amount             float64         `json:"amount"`

    Passenger         *UserSwagger      `json:"passenger,omitempty"`

    PickupLocationID   uint            `json:"pickup_location_id"`
    PickupLocation     LocationSwagger `json:"pickup_location"`

    DropoffLocationID  uint            `json:"dropoff_location_id"`
    DropoffLocation    LocationSwagger `json:"dropoff_location,omitempty"`

    DailyPackageID     *uint           `json:"daily_package_id,omitempty"`
    BoardingTime       *time.Time      `json:"boarding_time,omitempty"`
    DropoffTime        *time.Time      `json:"dropoff_time,omitempty"`
}

