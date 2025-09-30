package models

import (
	"gorm.io/gorm"
	"github.com/lib/pq"
)

type DriverSchedule struct {
	gorm.Model
	DriverID      uint           `json:"driver_id"`
	VehicleID     uint           `json:"vehicle_id"`
	PathID        uint           `json:"path_id"`
	DaysOfWeek    pq.StringArray `gorm:"type:text[]" json:"days_of_week"`
	DepartureTime string         `json:"departure_time"`
	IsActive      bool           `json:"is_active" gorm:"default:true"`

	Driver  Driver        `gorm:"foreignKey:DriverID"`
	Vehicle DriverVehicle `gorm:"foreignKey:VehicleID"`
	Path    Path          `gorm:"foreignKey:PathID"`
}