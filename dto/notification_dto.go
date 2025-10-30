package dto

type NotificationResponse struct {
	ID     uint   `json:"id"`
	TripId uint   `json:"trip_id,omitempty"`
	UserID uint   `json:"user_id"`
	Title  string `json:"title"`
	Type   string `json:"type"`
}
