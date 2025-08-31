package database

import (
	Models "Softdev_Backend/Models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
	db.AutoMigrate(&Models.User{})
}
