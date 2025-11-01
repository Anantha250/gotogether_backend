package utils

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"

	"gorm.io/gorm"
)

// function that load driver_offer based on diver_id for JSON response
func GetDriverOffersResponse(db *gorm.DB, driverID uint) ([]dto.DriverOfferResponse, error) {
	var offers []dto.DriverOfferResponse
	if err := db.Model(&models.DriverOffer{}).
		Select("id, driver_id, path_id, vehicle_id, dates, time, price_per_seat, original_seats, available_seats, status").
		Where("driver_id = ?", driverID).
		Scan(&offers).Error; err != nil {
		return nil, err
	}

	for i := range offers {
		pathResponse, err := GetPathForResponse(db, offers[i].PathID)
		if err != nil {
			return nil, err
		}
		offers[i].Path = *pathResponse

		vehicleResponse, err := GetDriverVehicleResponse(db, offers[i].DriverID, offers[i].VehicleID)
		if err != nil {
			return nil, err
		}
		offers[i].Vehicle = *vehicleResponse
	}
	return offers, nil
}
