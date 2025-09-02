package database

import (
	models "Softdev_Backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
    if err := db.AutoMigrate(&models.User{}); err != nil {
        panic("Failed to migrate database: " + err.Error())
    }
}

