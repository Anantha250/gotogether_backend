package models

import "gorm.io/gorm"

type Package struct {
	gorm.Model
	//ID pk
	CostumerID        uint   `json:"customer_id"`
	PrickupLocationID uint   `json:"pickup_location_id"`
	DropoffLocationID uint   `json:"dropoff_location_id"`
	PickupTime        string `json:"pickup_time"`

	Costumer        User     `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:CostumerID;"`
	PrickupLocation Location `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:PrickupLocationID;"`
	DropoffLocation Location `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;foreignKey:DropoffLocationID;"`
}
