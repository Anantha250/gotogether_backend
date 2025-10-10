package models

import "gorm.io/gorm"

type DriverVehicle struct {
	gorm.Model
	DriverID     uint   `json:"driver_id"`
	VehicleType  string `json:"vehicle_type"` // car, motorcycle
	ModelVehicle string `json:"model_vehicle"`
	LicensePlate string `json:"license_plate" gorm:"uniqueIndex"`
	Seats        int    `json:"seats"`
	Description  string `json:"description"`
	IsActive     bool   `json:"is_active" gorm:"default:true"`

	Driver Driver `gorm:"foreignKey:DriverID"`
}

type DriverVehicleSwagger struct {
	ID            uint   `json:"id"`
	DriverID     uint   `json:"driver_id"`
	VehicleType  string `json:"vehicle_type"` // car, motorcycle
	ModelVehicle string `json:"model_vehicle"`
	LicensePlate string `json:"license_plate" gorm:"uniqueIndex"`
	Seats        int    `json:"seats"`
	Description  string `json:"description"`
	IsActive     bool   `json:"is_active" gorm:"default:true"`

	Driver *UserSwagger `json:"driver,omitempty"`
}
