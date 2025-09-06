package models

import "gorm.io/gorm"

type Report struct {
	gorm.Model
	ReporterID uint
	TargetID   uint
	Reason     string
	Status     string 
}
