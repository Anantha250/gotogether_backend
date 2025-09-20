package models

import "gorm.io/gorm"

type Report struct {
	gorm.Model
	ReportedUserID uint   `json:"reported_user_id"`
	TripID         *uint  `json:"trip_id"`
	Detail         string `json:"detail"`
	Status         string `json:"status"`
	Score          uint   `json:"score"`

	ReportedUser User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ReportedUserID;"`
	Trip         Trip `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:TripID;"`
}
