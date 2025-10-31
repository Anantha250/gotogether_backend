package dto

import "time"

type PassengerTripResponse struct {
	TripID          uint                  `json:"trip_id"`
	Status          string                `json:"status"`
	PickupLocation  PathLocationResponse  `json:"pickup_location"`
	DropoffLocation PathLocationResponse  `json:"dropoff_location"`
	DistanceKm      float64               `json:"distance_km"`
	Capacity        int                   `json:"capacity"`
	Driver          UserResponse          `json:"driver"`
	DriverVehicle   DriverVehicleResponse `json:"driver_vehicle"`
	Amount          float64               `json:"amount"`
	BoardingTime    *time.Time            `json:"boarding_time,omitempty"`
	DropoffTime     *time.Time            `json:"dropoff_time,omitempty"`
	Reviews         []ReviewResponse      `json:"reviews,omitempty"`
}
