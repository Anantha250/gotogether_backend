package controllers

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/lib/pq"
	"gorm.io/gorm"
)

func AddDriverAccount(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driver := &models.Driver{}
		if err := c.BodyParser(driver); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}
		// Check if user id exists in users table
		var user models.User
		if err := db.First(&user, driver.UserID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "User not found",
			})
		}
		if err := db.Create(&driver).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot create driver account",
			})
		}
		return c.JSON(fiber.Map{
			"user":    user.Name,
			"user_id": driver.UserID,
			"license": driver.DrivingLicensePath,
		})
	}
}

func AddPassengerPackage(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerPackage := &models.PassengerPackage{}
		if err := c.BodyParser(passengerPackage); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}

		// Validate required fields
		if passengerPackage.PassengerID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "PassengerID is required",
			})
		}
		if passengerPackage.PickupLocationID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "PickupLocationID is required",
			})
		}
		if passengerPackage.DropoffLocationID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "DropoffLocationID is required",
			})
		}

		// Create the passenger package in database
		if err := db.Create(&passengerPackage).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot create passenger package",
			})
		}

		// Return the created package with ID
		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"passenger_id": passengerPackage.PassengerID,
			"dates":        passengerPackage.Dates,
			"time":         passengerPackage.Time,
			"LocationIDs":  []uint{passengerPackage.PickupLocationID, passengerPackage.DropoffLocationID},
		})
	}
}

type CreateDriverPackageRequest struct {
	DriverID    uint             `json:"driver_id"`
	PathID      uint             `json:"path_id"`
	Capacity    int              `json:"capacity"`
	Dates       models.DayArray  `json:"dates"`
	Time        models.DailyTime `json:"time"`
	LocationIDs []uint           `json:"location_ids"`
}

func AddDriverPackage(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := &CreateDriverPackageRequest{}
		if err := c.BodyParser(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}
		// check if driver id exist  in drivers table
		var driver models.Driver
		if err := db.First(&driver, req.DriverID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Driver not found",
			})
		}

		// Validate Dates
		if len(req.Dates) == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Dates are required",
			})
		}

		// If PathID is not provided, create a new path with the given LocationIDs
		if req.PathID == 0 {
			if len(req.LocationIDs) < 2 {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"error": "At least two locations are required to create a path",
				})
			}
			path, err := create_new_path_with_locations(req.LocationIDs, db)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Cannot create path for driver package",
				})
			}
			req.PathID = path.ID
		} else {
			// check if path id exist in paths table
			var path models.Path
			if err := db.First(&path, req.PathID).Error; err != nil {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
					"error": "Path not found",
				})
			}
		}
		driverPackage := &models.DriverPackage{
			DriverID: req.DriverID,
			PathID:   req.PathID,
			Capacity: req.Capacity,
			Dates:    req.Dates,
			Time:     req.Time,
			Status:   false, // default status to false
		}
		if err := db.Create(&driverPackage).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot create driver package",
			})
		}
		return c.JSON(fiber.Map{
			"driver_id": driver.UserID,
			"path_id":   driverPackage.PathID,
			"capacity":  driverPackage.Capacity,
			"status":    driverPackage.Status,
			"locations": req.LocationIDs,
			"dates":     driverPackage.Dates,
		})
	}
}

func GetDriverPackage(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverID := uint(c.QueryInt("driver_id"))
		if driverID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid driver ID",
			})
		}

		var driverPackage models.DriverPackage
		if err := db.Where("driver_id = ?", driverID).First(&driverPackage).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Driver package not found",
			})
		}

		return c.JSON(fiber.Map{
			"id":        driverPackage.ID,
			"driver_id": driverPackage.DriverID,
			"path_id":   driverPackage.PathID,
			"capacity":  driverPackage.Capacity,
			"dates":     driverPackage.Dates,
			"time":      driverPackage.Time,
		})
	}
}

type CreatePathRequest struct {
	LocationIDs []uint `json:"location_ids"`
}

func CreatePath(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req CreatePathRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Cannot parse JSON",
			})
		}
		fmt.Println(req.LocationIDs)

		path, err := create_new_path_with_locations(req.LocationIDs, db)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot create path",
			})
		}

		return c.Status(fiber.StatusCreated).JSON(fiber.Map{
			"message": "Path created successfully",
			"data":    path,
		})
	}
}

func create_new_path_with_locations(locationIDs []uint, db *gorm.DB) (*models.Path, error) {
	// Create a new path
	newPath := &models.Path{
		Name: "5555",
	}

	// Before saving: newPath.ID = 0
	fmt.Printf("Before saving - Path ID: %d\n", newPath.ID)

	// Create the path in database
	if err := db.Create(&newPath).Error; err != nil {
		return nil, err
	}

	// After saving: newPath.ID will be the actual database ID (e.g., 1, 2, 3...)
	fmt.Printf("After saving - Path ID: %d\n", newPath.ID)

	for i, locID := range locationIDs {
		pathLocation := &models.PathLocation{
			PathID:     newPath.ID, // This will now have the real ID (not 0)
			LocationID: locID,
			OrderNo:    i, // set order like order of path in list
		}
		if err := db.Create(&pathLocation).Error; err != nil {
			return nil, err
		}
	}

	return newPath, nil
}

func GetPath(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		pathID := c.QueryInt("id")
		fmt.Println("Path ID from params:", pathID)
		if pathID == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("Invalid path ID: %v", pathID),
			})
		}
		pathIDuint := uint(pathID)
		path, err := GetPathWithLocations(db, pathIDuint)
		if err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Path not found",
			})
		}

		return c.JSON(fiber.Map{
			"data": path,
		})
	}
}

// this function will find path by id and return list of location in order
func GetPathWithLocations(db *gorm.DB, pathID uint) (*dto.PathResponse, error) {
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

	// var path models.Path
	// if err := db.Where("id = ?", pathID).Preload("Locations", func(db *gorm.DB) *gorm.DB {
	// 	return db.Joins("JOIN path_locations ON path_locations.location_id = locations.id").Order("path_locations.order ASC")
	// }).First(&path).Error; err != nil {
	// 	return nil, err
	// }
	// return &path, nil
}

// func TestEndpoint(db *gorm.DB) fiber.Handler {
// 	return func(c *fiber.Ctx) error {
// 		// Create DateTime date = 13 9:00 AM
// 		selected_day := int32(13)                                       // Day of the month
// 		selected_time_only := time.Date(0, 1, 1, 8, 30, 0, 0, time.UTC) // 09:00:00

// 		// Calculate time range (5 minutes before to 1 hour after)
// 		start_time := selected_time_only.Add(-5 * time.Minute) // 08:55:00
// 		end_time := selected_time_only.Add(1 * time.Hour)      // 10:00:00

// 		// query for driver package that has date in their dates array that match the date 13
// 		// and time is within 5 minutes past and 1 hour ahead of selected_time and status have to be false
// 		var packages []models.DriverPackage
// 		if err := db.Where("dates @> ?", pq.Array([]int32{selected_day})).
// 			Where("time >= ? AND time <= ?", start_time.Format("15:04:05"), end_time.Format("15:04:05")).
// 			Where("status = ?", false).
// 			Find(&packages).Error; err != nil {
// 			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 				"error": "Cannot query driver packages",
// 			})
// 		}
// 		// for each driver package find passenger packages that their time is within range of 30 minutes before dive package time to 30 minutes adte drive package time
// 		// and their PickupLocation and DropoffLocation are in the path with pickup order < dropoff order
// 		// and number of selected package must not > Capacity in DriverPackage
// 		// and their status have to be false
// 		for _, pkg := range packages {
// 			// Convert DailyTime to time.Time, add/subtract time, then convert back to time strings
// 			pkgTime := time.Time(pkg.Time)
// 			startTime := pkgTime.Add(-30 * time.Minute)
// 			endTime := pkgTime.Add(30 * time.Minute)

// 			var passengerPackages []models.PassengerPackage
// 			if err := db.Joins("JOIN path_locations pickup_pl ON pickup_pl.location_id = passenger_packages.pickup_location_id AND pickup_pl.path_id = ?", pkg.PathID).
// 				Joins("JOIN path_locations dropoff_pl ON dropoff_pl.location_id = passenger_packages.dropoff_location_id AND dropoff_pl.path_id = ?", pkg.PathID).
// 				Where("passenger_packages.time BETWEEN ? AND ? AND passenger_packages.status = ? AND pickup_pl.order < dropoff_pl.order",
// 					startTime.Format("15:04:05"), endTime.Format("15:04:05"), false).
// 				Limit(pkg.Capacity).Find(&passengerPackages).Error; err != nil {
// 				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 					"error": "Cannot query passenger packages",
// 				})
// 			}

// 			// Optional: Print results for debugging
// 			fmt.Printf("Driver Package ID: %d, Found %d matching passenger packages\n", pkg.ID, len(passengerPackages))
// 		}

// 		return c.JSON(fiber.Map{
// 			"message":        "Test endpoint is working!",
// 			"start_time":     start_time.Format("15:04:05"),
// 			"end_time":       end_time.Format("15:04:05"),
// 			"selected_day":   selected_day,
// 			"selected_time":  selected_time_only.Format("15:04:05"),
// 			"found_packages": len(packages),
// 			"packages":       packages,
// 		})
// 	}
// }

func TestEndpoint(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		selected_day := int32(13)                                       // Day of the month
		selected_time_only := time.Date(0, 1, 1, 8, 30, 0, 0, time.UTC) // 09:00:00

		// Calculate time range (5 minutes before to 1 hour after)
		start_time := selected_time_only.Add(-5 * time.Minute) // 08:55:00
		end_time := selected_time_only.Add(1 * time.Hour)      // 10:00:00

		var driverOffers []models.DriverOffer
		if err := db.Table("driver_offers").Select("id, driver_id, path_id, vehicle_id, time, available_seats, price_per_seat").
			Where("status = ? AND available_seats > 0 AND dates @> ? AND time BETWEEN ? AND ?", false, pq.Array([]int32{selected_day}), start_time.Format("15:04"), end_time.Format("15:04")).
			Find(&driverOffers).Error; err != nil {
			fmt.Println("Error fetching driver offers:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Cannot query driver offers",
			})
		}
		offer := driverOffers[0]
		start_Time := time.Time(offer.Time).Add(30 * time.Minute)
		end_Time := start_Time.Add(1 * time.Hour)

		var passengerRequests []models.PassengerRequest
		if err := db.Joins("JOIN path_locations pickup_pl ON pickup_pl.location_id = passenger_requests.pickup_location_id AND pickup_pl.path_id = ?", offer.PathID).
			Joins("JOIN path_locations dropoff_pl ON dropoff_pl.location_id = passenger_requests.dropoff_location_id AND dropoff_pl.path_id = ?", offer.PathID).
			Where("passenger_requests.time BETWEEN ? AND ? AND passenger_requests.status = ? AND pickup_pl.order < dropoff_pl.order",
				start_Time.Format("15:04:05"), end_Time.Format("15:04:05"), false).
			Limit(offer.AvailableSeats).Find(&passengerRequests).Error; err != nil {
			fmt.Println("Error fetching passenger requests:", err)
		}
		return c.JSON(fiber.Map{
			"matched package amount": len(passengerRequests),
			"passenger_requests":     passengerRequests,
		})
	}
}
