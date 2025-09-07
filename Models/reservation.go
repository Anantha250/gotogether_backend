package models

import (
	"gorm.io/gorm"
)

type Reservation struct {
	gorm.Model
	//ID pk
	CustomerID uint `json:"customer_id"`
	TripID     uint `json:"trip_id"`
	Seats      uint `json:"seats"`
	Price      uint `json:"price"`

	Trip     Trip `gorm:"foreignKey:TripID"`
	Customer User `gorm:"foreignKey:CustomerID"`
}