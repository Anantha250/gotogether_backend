package utils

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"

	"gorm.io/gorm"
)

// function to get driver_vehicle for JSON response
func GetDriverVehicleResponse(db *gorm.DB, driverID uint, vehicleID uint) (*dto.DriverVehicleResponse, error) {
	var vehicle dto.DriverVehicleResponse
	if err := db.Model(&models.DriverVehicle{}).
		Select("driver_id, vehicle_type, model_vehicle, license_plate, seats, description").
		Where("driver_id = ? AND id = ?", driverID, vehicleID).
		First(&vehicle).Error; err != nil {
		return nil, err
	}
	return &vehicle, nil
}
