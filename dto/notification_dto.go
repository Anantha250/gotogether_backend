package dto

type NotificationResponse struct {
	ID            uint   `json:"id"`
	ReservationID uint   `json:"reservation_id,omitempty"`
	UserID        uint   `json:"user_id"`
	Title         string `json:"title"`
	Type          string `json:"type"`
}
