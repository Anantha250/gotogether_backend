package models

type RegisterRequest struct {
	Name            string `json:"name" form:"name"`
	Email           string `json:"email" form:"email"`
	Password        string `json:"password" form:"password"`
	ConfirmPassword string `json:"confirm_password" form:"confirm_password"`
	Phone           string `json:"phone" form:"phone"`
	Birthdate       string `json:"birthdate" form:"birthdate" validate:"required"`
	Gender          string `json:"gender" form:"gender" validate:"oneof=male female other" gorm:"default:'other'"`
	// ProfilePicture will be handled via c.FormFile() in the controller
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
