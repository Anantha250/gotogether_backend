package dto

import (
	"Softdev_Backend/models"
)

type DriverOfferResponse struct {
	ID       uint `json:"id"`
	DriverID uint `json:"driver_id"`
	// Vehicle        DriverVehicleResponse `json:"vehicle"`
	PathID         uint             `json:"path_id"`
	Dates          models.DayArray  `gorm:"type:smallint[]" json:"dates"`
	Time           models.DailyTime `json:"time"`
	PricePerSeat   float32          `json:"price_per_seat"`
	OriginalSeats  int              `json:"original_seats"`
	AvailableSeats int              `json:"available_seats"`
	Status         bool             `json:"status"`
}
