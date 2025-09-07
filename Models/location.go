package models

import (
	"gorm.io/gorm"
)

type Location struct {
	gorm.Model
	//ID pk
	Lat  float64 `json:"lat"`  //latitude
	Long float64 `json:"long"` //longitude
}