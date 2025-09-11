package models

import "gorm.io/gorm"

// Path เก็บชุดของ Location ที่เรียงกันเป็นเส้นทาง
type Path struct {
    gorm.Model
    Name      string      `json:"name"`
    Locations []*Location `gorm:"many2many:path_locations;" json:"locations"`
}