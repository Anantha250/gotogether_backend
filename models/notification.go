package models

import "gorm.io/gorm"

type Notification struct {
	gorm.Model
	//ID pk
	UserID        uint            `json:"user_id"`
	ReservationID uint            `json:"reservation_id,omitempty"`
	Title         string          `json:"title"`
	Type          string          `json:"type"` // e.g., "info", "warning", "alert"
	ReadAt        *gorm.DeletedAt `json:"read_at"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserID;"`
}
