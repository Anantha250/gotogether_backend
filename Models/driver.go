package models

import "gorm.io/gorm"

type Driver struct {
    gorm.Model
    UserID        uint   `json:"user_id" gorm:"unique"`
    VehicleType   string `json:"vehicle_type"`   // car, motorcycle
    LicensePlate  string `json:"license_plate"`
    DrivingLicense string `json:"driving_license"`
}
