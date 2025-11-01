package models

import "gorm.io/gorm"

// Path เก็บชุดของ Location ที่เรียงกันเป็นเส้นทาง
type Path struct {
	gorm.Model
	Name      string      `json:"name"`
	Locations []*Location `gorm:"many2many:path_locations;joinForeignKey:PathID;joinReferences:LocationID;" json:"locations"`
	DriverID  *uint       `json:"driver_id,omitempty"`
	Driver    User        `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
}

// PathLocation is the custom join table with order field
type PathLocation struct {
	PathID     uint `gorm:"primaryKey" json:"path_id"`
	LocationID uint `gorm:"primaryKey" json:"location_id"`
	Order      int  `json:"order"` // Order of the location in the path
}
