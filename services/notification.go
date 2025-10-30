package services

import (
	"Softdev_Backend/models"

	"gorm.io/gorm"
)

// Add your notification service functions here

// create notification
func CreateNotification(userID uint, title string, typ string, tripID *uint) *models.Notification {
	notification := &models.Notification{
		UserID: userID,
		Title:  title,
		Type:   typ,
	}
	if tripID != nil {
		notification.TripID = *tripID
	}
	return notification
}

func SaveNotification(db *gorm.DB, notification *models.Notification) error {
	if err := db.Create(notification).Error; err != nil {
		return err
	}
	return nil
}
