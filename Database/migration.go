package database

import (
	Models "Softdev_Backend/models"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) {
    if err := db.AutoMigrate(&Models.User{},
         &Models.Driver{}, 
         &Models.Transaction{},
         &Models.Escrow{},
         &Models.Trip{},
         &Models.Report{},
         ); err != nil {
        panic("Failed to migrate database: " + err.Error())
    }
}

