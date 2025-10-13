package models

import (
	"time"

	"gorm.io/gorm"
)

type Role string

const (
	RoleUser   Role = "user"
	RoleDriver Role = "driver"
	RoleAdmin  Role = "admin"
)

type User struct {
	gorm.Model
	ID             uint   `json:"id" gorm:"primaryKey"`
	Name           string `json:"name"`
	Email          string `json:"email" gorm:"uniqueIndex"`
	Password       string `json:"password,omitempty"`
	Balance        int64  `json:"balance"`
	Role           Role   `json:"role"`
	IsBanned       bool   `json:"is_banned"`
	Gender         string `json:"gender"`
	Phone          string `json:"phone"`
	ProfilePicture string `json:"profile_picture"`
	Birthdate	  time.Time `json:"birthdate"`

	// LicensePicture string `json:"license_picture"`
	// CarPicture     string `json:"car_picture"`
	// DriverProfile Driver `json:"driver_profile" gorm:"foreignKey:UserID"`
}

type UserSwagger struct {
	ID      uint    `json:"id"`
	Name    string  `json:"name"`
	Email   string  `json:"email"`
	Balance float64 `json:"balance"`
	Role    string  `json:"role"`
}

type UpdateProfileInput struct {
    Name   string `json:"name"`
    Phone  string `json:"phone"`
    Gender string `json:"gender"`
}

type UpdateProfileResponse struct {
    Message string `json:"message"`
    User    struct {
        ID     uint   `json:"id"`
        Name   string `json:"name"`
        Phone  string `json:"phone"`
        Gender string `json:"gender"`
    } `json:"user"`
}

type ErrorResponse struct {
    Error string `json:"error"`
}

func FindUserByEmail(db *gorm.DB, email string) (*User, error) {
	var user User
	result := db.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error
	}
	return &user, nil
}

func CreateUser(db *gorm.DB, email, name string) (*User, error) {
	user := User{Email: email, Name: name}
	result := db.Create(&user)
	return &user, result.Error
}

func UpdateUser(db *gorm.DB, user *User) error {
	return db.Save(user).Error
}
