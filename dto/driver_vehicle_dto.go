package dto

type DriverVehicleResponse struct {
	DriverID     uint   `json:"driver_id"`
	VehicleType  string `json:"vehicle_type"`
	ModelVehicle string `json:"model_vehicle"`
	LicensePlate string `json:"license_plate" gorm:"uniqueIndex"`
	Seats        int    `json:"seats"`
	Description  string `json:"description"`
}
