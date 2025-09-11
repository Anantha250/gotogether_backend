package models

import "gorm.io/gorm"

// Location เก็บข้อมูลพิกัดของสถานที่ที่ผู้ใช้บันทึกไว้
type Location struct {
    gorm.Model
    Name    string  `json:"name"`    // เช่น "บ้าน", "ที่ทำงาน"
    Lat     float64 `json:"lat"`
    Lng     float64 `json:"lng"`
    UserID  uint    `json:"user_id"` // ระบุว่าเป็นสถานที่ของ User คนไหน
    User    User    `gorm:"foreignKey:UserID"`
}