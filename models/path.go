package models

import "gorm.io/gorm"

// ตารางหลัก
type Path struct {
    gorm.Model
    Name string `json:"name"`

    PathLocations []PathLocation `json:"-"` 

    Locations []*Location `gorm:"many2many:path_locations;" json:"locations,omitempty"`

    DriverID *uint `json:"driver_id,omitempty"`
    Driver   User  `gorm:"foreignKey:DriverID" json:"driver,omitempty"`
}

type PathSwagger struct {
    ID        uint              `json:"id"`
    Name      string            `json:"name"`
    Locations []LocationSwagger `json:"locations"`
    DriverID  *uint             `json:"driver_id,omitempty"`
    Driver    *UserSwagger      `json:"driver,omitempty"`
}

type PathLocation struct {
    PathID     uint `gorm:"primaryKey"`
    LocationID uint `gorm:"primaryKey"`
    OrderNo    int

    Location Location
}

func (PathLocation) TableName() string {
    return "path_locations"
}
