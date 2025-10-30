package models

import "gorm.io/gorm"

type Notification struct {
	gorm.Model
	//ID pk
	UserID uint            `json:"user_id"`
	Title  string          `json:"title"`
	ReadAt *gorm.DeletedAt `json:"read_at"`

	User User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:UserID;"`
}
