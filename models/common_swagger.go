package models

import (
	
)

type DriverConfirmationRequest struct {
	Action string `json:"action" example:"confirm" enums:"confirm,reject" validate:"required,oneof=confirm reject"`
}

type ConfirmationResponse struct {
	Message       string `json:"message" example:"Reservation confirmed successfully."`
	ReservationID int    `json:"reservation_id" example:"12"`
	Status        string `json:"status" example:"confirmed"`
	Action        string `json:"action" example:"confirm"`
}

