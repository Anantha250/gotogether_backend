package dto

import "time"

type ReportResponse struct {
	ID           uint          `json:"id"`
	ReportedUser UserResponse  `json:"reported_user"`
	Trip         *TripResponse `json:"trip,omitempty"`
	Detail       string        `json:"detail"`
	Status       string        `json:"status"`
	Score        uint          `json:"score"`
}

type UserResponse struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Email          string `json:"email"`
	ProfilePicture string `json:"profile_picture"`
}

type TripResponse struct {
	ID           uint                  `json:"id"`
	Driver       UserResponse          `json:"driver"`
	Passenger    *UserResponse         `json:"passenger,omitempty"`
	Amount       float64               `json:"amount"`
	CarType      string                `json:"car_type"`
	Status       string                `json:"status"`
	Reservations []ReservationResponse `json:"reservations"`
}

type ReservationResponse struct {
	ID          uint    `json:"id"`
	PassengerID uint    `json:"passenger_id"`
	Seats       int     `json:"seats"`
	Status      string  `json:"status"`
	Amount      float64 `json:"amount"`
}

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

type DriverVehicleResponse struct {
	DriverID     uint   `json:"driver_id"`
	VehicleType  string `json:"vehicle_type"`
	ModelVehicle string `json:"model_vehicle"`
	LicensePlate string `json:"license_plate" gorm:"uniqueIndex"`
	Seats        int    `json:"seats"`
	Description  string `json:"description"`
}

type ReviewResponse struct {
	Score   uint   `json:"score"`
	Comment string `json:"comment"`
}

type DriverTripResponse struct {
	TripID             uint                  `json:"trip_id"`
	Status             string                `json:"status"`
	PathName           string                `json:"path_name"`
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
