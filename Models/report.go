package models

import "gorm.io/gorm"

type Report struct {
	gorm.Model
	ReporterUserID uint   `json:"reporter_user_id"` //คนที่รีพอร็ต
	TripID         *uint  `json:"trip_id,omitempty"`
	Detail         string `json:"detail"`
	Status         string `json:"status"`

	ReporterUser User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:ReporterUserID;"`
	Trip         Trip `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:TripID;"`
}

type ReportRequestSwagger struct {
    Detail string  `json:"detail"`
    TripID *uint   `json:"trip_id,omitempty"`
}

