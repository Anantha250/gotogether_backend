package models

import "gorm.io/gorm"

type Review struct {
	gorm.Model
	ReviewerUserID uint   `json:"reporter_user_id"`
	TripID         *uint  `json:"trip_id"`
	Detail         string `json:"detail"`
	Score          uint   `json:"score"`

	ReviewerUser User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ReviewerUserID;"`
	Trip         Trip `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;foreignKey:TripID;"`
}
