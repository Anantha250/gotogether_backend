package dto

type ReservationResponse struct {
	ID          uint    `json:"id"`
	PassengerID uint    `json:"passenger_id"`
	Seats       int     `json:"seats"`
	Status      string  `json:"status"`
	Amount      float64 `json:"amount"`
}
