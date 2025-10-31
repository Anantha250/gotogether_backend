package dto

import "time"

type DriverTripResponse struct {
	TripID             uint                  `json:"trip_id"`
	Status             string                `json:"status"`
	PathLocations      []PathLocationResponse  `json:"path_locations"`
	Capacity           int                   `json:"capacity"`
	Driver             UserResponse          `json:"driver"`
	DriverVehicle      DriverVehicleResponse `json:"driver_vehicle"`
	Amount             float64               `json:"amount"`
	Reservations       []ReservationResponse `json:"reservations"`
	Reviews            []ReviewResponse      `json:"reviews,omitempty"`
	DistanceKm         float64               `json:"distance_km"`
	DurationSec        int                   `json:"duration_sec"`
	ScheduledStartTime time.Time             `json:"scheduled_start_time"`
}
