package services

import (
	"Softdev_Backend/models"

	"gorm.io/gorm"
)

// Add your notification service functions here

// create notification
func CreateNotification(userID uint, title string, typ string, resID *uint) *models.Notification {
	notification := &models.Notification{
		UserID: userID,
		Title:  title,
		Type:   typ,
	}
	if resID != nil {
		notification.ReservationID = *resID
	}
	return notification
}

func SaveNotification(db *gorm.DB, notification *models.Notification) error {
	if err := db.Create(notification).Error; err != nil {
		return err
	}
	return nil
}

// Send Notification
func SendNotification(db *gorm.DB, userID uint, title string, typ string, resID *uint) error {
	notification := CreateNotification(userID, title, typ, resID)
	return SaveNotification(db, notification)
}
