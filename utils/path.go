package utils

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"

	"gorm.io/gorm"
)

// function to get path with locations odered by order field in PathLocation
func GetPathWithOrderedLocations(db *gorm.DB, pathID uint) (*models.Path, error) {
	var path models.Path
	if err := db.Preload("Locations", func(db *gorm.DB) *gorm.DB {
		return db.Joins("JOIN path_locations ON path_locations.location_id = locations.id").
			Where("path_locations.path_id = ?", pathID).
			Order("path_locations.order_no ASC")
	}).First(&path, pathID).Error; err != nil {
		return nil, err
	}
	return &path, nil
}

// Get Path for JSON response
func GetPathForResponse(db *gorm.DB, pathID uint) (*dto.PathResponse, error) {
	// Step 1: Get path info
	var pathID_result uint
	if err := db.Model(&models.Path{}).
		Select("id").
		Where("id = ?", pathID).
		First(&pathID_result).Error; err != nil {
		return nil, err
	}

	// Step 2: Get locations in order using a single query
	var locations []dto.LocationResponse
	if err := db.Table("locations").
		Select("locations.id, locations.name"). // Select location ID and name
		Joins("JOIN path_locations ON path_locations.location_id = locations.id").
		Where("path_locations.path_id = ?", pathID).
		Order("path_locations.order_no ASC").
		Scan(&locations).Error; err != nil {
		return nil, err
	}

	// Step 3: Build response (no loop needed!)
	return &dto.PathResponse{
		ID:                pathID_result,
		LocationResponses: locations,
	}, nil
}
