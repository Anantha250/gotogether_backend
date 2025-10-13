package models

type RegisterRequest struct {
	Name            string `json:"name"`
	Email           string `json:"email"`
	Password        string `json:"password"`
	ConfirmPassword string `json:"confirm_password"`
	Phone           string `json:"phone"`
	Birthdate       string `json:"birthdate"`
	Gender          string `json:"gender"`
}

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}
