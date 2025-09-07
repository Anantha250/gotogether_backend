package models

import "gorm.io/gorm"

type Escrow struct {
    gorm.Model
    UserID  *uint   `json:"user_id"` // null ถ้าเป็นกองกลาง
    Balance float64 `json:"balance"`
}