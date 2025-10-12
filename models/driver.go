package models

import "gorm.io/gorm"

type Driver struct {
	gorm.Model
	UserID         uint   `json:"user_id" gorm:"unique"`
	DrivingLicense string `json:"driving_license"`

	Vehicles []DriverVehicle `json:"vehicles"`

	BankAccountName  string `json:"bank_account_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankName          string `json:"bank_name"`
	BankCode          string `json:"bank_code"`
}

type DriverSwagger struct {
	ID            uint   `json:"id"`
	UserID       uint   `json:"user_id"`
	DrivingLicense string `json:"driving_license"`

	Vehicles []DriverVehicleSwagger `json:"vehicles"`

	BankAccountName   string `json:"bank_account_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankName          string `json:"bank_name"`
	BankCode          string `json:"bank_code"`
}
