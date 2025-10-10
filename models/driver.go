package models

import "gorm.io/gorm"

type Driver struct {
	gorm.Model
	UserID         uint   `json:"user_id" gorm:"unique"`
	DrivingLicense string `json:"driving_license"`

	Vehicles []DriverVehicle `json:"vehicles"`
}

type DriverSwagger struct {
	ID            uint   `json:"id"`
	UserID       uint   `json:"user_id"`
	DrivingLicense string `json:"driving_license"`

	Vehicles []DriverVehicleSwagger `json:"vehicles"`
}
