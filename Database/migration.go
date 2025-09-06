package database

import (
	Models "Softdev_Backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
    if err := db.AutoMigrate(&Models.User{}, &Models.Driver{}, &Models.Transaction{}); err != nil {
        panic("Failed to migrate database: " + err.Error())
    }
}

