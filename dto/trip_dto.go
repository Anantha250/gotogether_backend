package dto

type TripResponse struct {
	ID           uint                  `json:"id"`
	Driver       UserResponse          `json:"driver"`
	Passenger    *UserResponse         `json:"passenger,omitempty"`
	Amount       float64               `json:"amount"`
	CarType      string                `json:"car_type"`
	Status       string                `json:"status"`
	Reservations []ReservationResponse `json:"reservations"`
}
