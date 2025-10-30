package models

import (
	"gorm.io/gorm"
)

type Cancellation struct {
	gorm.Model
	ReservationID  uint   `json:"reservation_id"`
	UserID         uint   `json:"user_id"`
	Reason         string `json:"reason"`
	PenaltyApplied bool   `json:"penalty_applied"`
	Type           string `json:"type"`

	Reservation Reservation `gorm:"foreignKey:ReservationID"`
	User        User        `gorm:"foreignKey:UserID"`
}
