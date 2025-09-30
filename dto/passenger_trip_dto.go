package dto

import "time"

type PassengerTripResponse struct {
	TripID        uint                  `json:"trip_id"`
	Status        string                `json:"status"`
	PathName      string                `json:"path_name"`
	Capacity      int                   `json:"capacity"`
	Driver        UserResponse          `json:"driver"`
	DriverVehicle DriverVehicleResponse `json:"driver_vehicle"`
	Amount        float64               `json:"amount"`
	BoardingTime  *time.Time            `json:"boarding_time,omitempty"`
	DropoffTime   *time.Time            `json:"dropoff_time,omitempty"`
	Reviews       []ReviewResponse      `json:"reviews,omitempty"`
}
