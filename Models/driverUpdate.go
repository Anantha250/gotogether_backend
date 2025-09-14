package models

type DriverUpdate struct {
	TripID string  `json:"trip_id"`
	Lat    float64 `json:"lat"`
	Lng    float64 `json:"lng"`
}
