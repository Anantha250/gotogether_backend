package models

import "gorm.io/gorm"

type Driver struct {
	gorm.Model
	UserID             uint   `json:"user_id" gorm:"unique"`
	DrivingLicensePath string `json:"driving_license_url"`

	Vehicles []DriverVehicle `json:"vehicles"`

	BankAccountName   string `json:"bank_account_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankName          string `json:"bank_name"`
	BankCode          string `json:"bank_code"`
}

type DriverSwagger struct {
	ID                 uint   `json:"id"`
	UserID             uint   `json:"user_id"`
	DrivingLicensePath string `json:"driving_license_url"`

	Vehicles []DriverVehicleSwagger `json:"vehicles"`

	BankAccountName   string `json:"bank_account_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankName          string `json:"bank_name"`
	BankCode          string `json:"bank_code"`
}
