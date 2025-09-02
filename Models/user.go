package models

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"uniqueIndex"`
	Password string `json:"password,omitempty"`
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
