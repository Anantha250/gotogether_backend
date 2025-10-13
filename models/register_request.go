package models

import "time"

type RegisterRequest struct {
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Password        string    `json:"password"`
	ConfirmPassword string    `json:"confirm_password"`
	Phone           string    `json:"phone"`
	Birthdate       time.Time `json:"birthdate" validate:"required"`
	Gender          string    `json:"gender" validate:"oneof=male female other" gorm:"default:'other'"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
