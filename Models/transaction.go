package models

import "gorm.io/gorm"

type TransactionType string

const (
	TopUp   TransactionType = "topup"
	Payment TransactionType = "payment"
	Withdraw TransactionType = "withdraw"
)

type Transaction struct {
	gorm.Model
	UserID uint            `json:"user_id"`
	Amount int64           `json:"amount"`
	Type   TransactionType `json:"type"`
	Status string          `json:"status"` // pending, success, failed
	User   User            `gorm:"foreignKey:UserID"`
}
