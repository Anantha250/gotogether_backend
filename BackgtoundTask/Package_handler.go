package backgtoundtask

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	models "Softdev_Backend/models"
)

func StartPackageStatusUpdater(db *gorm.DB) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		updatePackageStatuses(db)
	}
}

func updatePackageStatuses(db *gorm.DB) {
	now := time.Now().Add(1 * time.Hour).Add(30 * time.Minute) // 1.5 hours ahead
	startTime := now.Add(-30 * time.Minute)
	endTime := now.Add(30 * time.Minute)

	var driverPackages []models.DriverPackage
	if err := db.Where("time BETWEEN ? AND ? AND status = ?", startTime, endTime, false).Find(&driverPackages).Error; err != nil {
		fmt.Println("Error fetching packages:", err)
		return
	}
	for _, pkg := range driverPackages {
		// Update package status logic here
		pkg.Status = true
		startTime := time.Time(pkg.Time).Add(-30 * time.Minute)
		endTime := time.Time(pkg.Time).Add(30 * time.Minute)
		// find PassengerPackages that their time with in past 30 minutes to 30 minutes ahead of Time in DriverPackage
		// and their PickupLocation and DropoffLocation are in the path with pickup order < dropoff order
		// and number of selected package must not > Capacity in DriverPackage
		var passengerPackages []models.PassengerPackage
		if err := db.Joins("JOIN path_locations pickup_pl ON pickup_pl.location_id = passenger_packages.pickup_location_id AND pickup_pl.path_id = ?", pkg.PathID).
			Joins("JOIN path_locations dropoff_pl ON dropoff_pl.location_id = passenger_packages.dropoff_location_id AND dropoff_pl.path_id = ?", pkg.PathID).
			Where("passenger_packages.time BETWEEN ? AND ? AND passenger_packages.status = ? AND pickup_pl.order < dropoff_pl.order", startTime, endTime, false).
			Limit(pkg.Capacity).Find(&passengerPackages).Error; err != nil {
			fmt.Println("Error fetching passenger packages:", err)
			continue
		}
		// select passengerPackages and update their status to true
		for _, pPkg := range passengerPackages {
			pPkg.Status = true
			if err := db.Save(&pPkg).Error; err != nil {
				fmt.Println("Error updating passenger package status:", err)
			}
		}
		if err := db.Save(&pkg).Error; err != nil {
			fmt.Println("Error updating package status:", err)
		}
	}
}
