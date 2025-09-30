package dto

type ReportResponse struct {
	ID           uint          `json:"id"`
	ReporterUser UserResponse  `json:"reporter_user"`
	Trip         *TripResponse `json:"trip,omitempty"`
	Detail       string        `json:"detail"`
	Status       string        `json:"status"`
}
