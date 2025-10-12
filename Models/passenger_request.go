package models

import (
	"gorm.io/gorm"
)

// type PassengerRequest struct {
// 	gorm.Model
// 	PassengerID       uint      `json:"passenger_id"`
// 	PickupLocationID  uint      `json:"pickup_location_id"`
// 	DropoffLocationID uint      `json:"dropoff_location_id"`
// 	RequestDate       time.Time `gorm:"index" json:"request_date"`
// 	DesiredTimeStart  string    `json:"desired_time_start"` // "HH:MM"
// 	DesiredTimeEnd    string    `json:"desired_time_end"`   // "HH:MM"
// 	SeatsRequired     int       `json:"seats_required"`
// 	Status            string    `json:"status"` // "pending", "matched", "expired"
// 	ResultingTripID   *uint     `json:"resulting_trip_id,omitempty"`

// 	Passenger       User     `gorm:"foreignKey:PassengerID"`
// 	PickupLocation  Location `gorm:"foreignKey:PickupLocationID"`
// 	DropoffLocation Location `gorm:"foreignKey:DropoffLocationID"`
// }

type PassengerRequest struct {
	gorm.Model
	PassengerID       uint      `json:"passenger_id"`
	PickupLocationID  uint      `json:"pickup_location_id"`
	DropoffLocationID uint      `json:"dropoff_location_id"`
	Dates             DayArray  `gorm:"type:smallint[]" json:"dates"`
	Time              DailyTime `gorm:"type:time without time zone" json:"time"`
	SeatsRequired     uint      `json:"seats_required"`
	Status            bool      `json:"status"` // e.g., "active", "cancelled"

	Passenger       User     `gorm:"foreignKey:PassengerID"`
	PickupLocation  Location `gorm:"foreignKey:PickupLocationID"`
	DropoffLocation Location `gorm:"foreignKey:DropoffLocationID"`
}
