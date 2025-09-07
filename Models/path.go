package models

import "gorm.io/gorm"

type Path struct {
	gorm.Model
	DriverID uint `json:"driver_id"`

	Driver Driver `gorm:"foreignKey:DriverID"`
}