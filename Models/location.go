package models

import "gorm.io/gorm"

// Location เก็บข้อมูลพิกัดของสถานที่ที่ผู้ใช้บันทึกไว้
type Location struct {
    gorm.Model
    Name    string  `json:"name"`
    Lat     float64 `json:"lat"`
    Lng     float64 `json:"lng"`

    Distance float64 `json:"distance" gorm:"-"`
}

type LocationSwagger struct {
    ID      uint    `json:"id"`
    Name    string  `json:"name"`
    Lat     float64 `json:"lat"`
    Lng     float64 `json:"lng"`
    Distance float64 `json:"distance"`
}