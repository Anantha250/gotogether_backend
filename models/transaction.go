package models

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string

const (
	TopUp    TransactionType = "topup"
	Payment  TransactionType = "payment"
	Withdraw TransactionType = "withdraw"
)

type Transaction struct {
	gorm.Model
	UserID    uint            `json:"user_id"`
	Amount    int64           `json:"amount"`
	Type      TransactionType `json:"type"`   // topup, payment_to_escrow, release_to_driver, platform_fee
	Status    string          `json:"status"` // pending, success, failed
	User      User            `gorm:"foreignKey:UserID"`
	RelatedID *uint           `json:"related_id"` // เอาไว้อ้างอิง trip หรือ driver
}	

type TransactionSwagger struct {
    ID        uint      `json:"id"`
    UserID    uint      `json:"user_id"`
    Amount    int64     `json:"amount"`
    Type      string    `json:"type"`
    Status    string    `json:"status"`
    CreatedAt time.Time `json:"created_at"`
}