package services

import (
	"Softdev_Backend/models"
	"Softdev_Backend/utils"
	"fmt"
	"sync"
	"time"

	"github.com/lib/pq"
	"gorm.io/gorm"
)

var (
	matcherMutex sync.Mutex
)

func MatchOfferWithRequest(db *gorm.DB) {
	// Prevent concurrent execution
	if !matcherMutex.TryLock() {
		fmt.Println("CRON JOB: MatchOfferWithRequest already running, skipping this execution")
		return
	}
	defer matcherMutex.Unlock()

	fmt.Println("CRON JOB: Starting daily declarative trip matching...")
	now := time.Now()
	// t := time.Date(now.Year(), now.Month(), 3, 0, 45, 0, 0, now.Location()) // เปลี่ยนเป็น t := time.Now().Add(2 * time.Hour) ถ้าจะใช้จริง
	t := now
	start_time := t.Add(-1 * time.Hour)
	end_time := t.Add(1 * time.Hour)
	var driverOffers []models.DriverOffer
	// Handle windows that cross midnight (e.g., 23:40 -> 00:40)
	if end_time.Hour() < start_time.Hour() {
		// Cross-day window: time >= start OR time <= end, and dates overlap today or next day
		nextDay := int32(t.AddDate(0, 0, 1).Day())
		if err := db.Table("driver_offers").Select("id, driver_id, path_id, vehicle_id, time, available_seats, price_per_seat").
			Preload("Vehicle").
			Where("status = ? AND available_seats > 0 AND dates && ? AND (time >= ? OR time <= ?)",
				false, pq.Array([]int32{int32(t.Day()), nextDay}), start_time.Format("15:04"), end_time.Format("15:04")).
			Find(&driverOffers).Error; err != nil {
			fmt.Println("Error fetching driver offers:", err)
			return
		}
	} else {
		// Normal window: simple BETWEEN on same day
		if err := db.Table("driver_offers").Select("id, driver_id, path_id, vehicle_id, time, available_seats, price_per_seat").
			Preload("Vehicle").
			Where("status = ? AND available_seats > 0 AND dates @> ? AND time BETWEEN ? AND ?", false, pq.Array([]int32{int32(t.Day())}), start_time.Format("15:04"), end_time.Format("15:04")).
			Find(&driverOffers).Error; err != nil {
			fmt.Println("Error fetching driver offers:", err)
			return
		}
	}
	if len(driverOffers) == 0 {
		fmt.Println("CRON JOB: No driver offers to match. in range", start_time.Format("15:04"), "to", end_time.Format("15:04"))
	}
	for _, offer := range driverOffers {
		// Match each offer with the corresponding user requests
		start_time := time.Time(offer.Time).Add(30 * time.Minute)
		end_time := start_time.Add(1 * time.Hour)

		var passengerRequests []models.PassengerRequest
		if end_time.Hour() < start_time.Hour() {
			fmt.Println("cross midnight passenger")
			// Cross-midnight: time >= start OR time <= end
			if err := db.Joins("JOIN path_locations pickup_pl ON pickup_pl.location_id = passenger_requests.pickup_location_id AND pickup_pl.path_id = ?", offer.PathID).
				Joins("JOIN path_locations dropoff_pl ON dropoff_pl.location_id = passenger_requests.dropoff_location_id AND dropoff_pl.path_id = ?", offer.PathID).
				Where("(passenger_requests.time >= ? OR passenger_requests.time <= ?) AND passenger_requests.status = ? AND passenger_requests.vehicle_type = ? AND pickup_pl.order_no < dropoff_pl.order_no",
					start_time.Format("15:04:05"), end_time.Format("15:04:05"), false, offer.Vehicle.VehicleType).
				Preload("PickupLocation").
				Preload("DropoffLocation").
				Limit(offer.AvailableSeats).Find(&passengerRequests).Error; err != nil {
				fmt.Println("Error fetching passenger requests:", err)
				continue
			}
		} else {
			// Normal window: BETWEEN
			if err := db.Joins("JOIN path_locations pickup_pl ON pickup_pl.location_id = passenger_requests.pickup_location_id AND pickup_pl.path_id = ?", offer.PathID).
				Joins("JOIN path_locations dropoff_pl ON dropoff_pl.location_id = passenger_requests.dropoff_location_id AND dropoff_pl.path_id = ?", offer.PathID).
				Where("passenger_requests.time BETWEEN ? AND ? AND passenger_requests.status = ? AND passenger_requests.vehicle_type = ? AND pickup_pl.order_no < dropoff_pl.order_no",
					start_time.Format("15:04:05"), end_time.Format("15:04:05"), false, offer.Vehicle.VehicleType).
				Preload("PickupLocation").
				Preload("DropoffLocation").
				Limit(offer.AvailableSeats).Find(&passengerRequests).Error; err != nil {
				fmt.Println("Error fetching passenger requests:", err)
				continue
			}
		}

		if len(passengerRequests) == 0 {
			fmt.Println("No matching passenger requests for offer ID:", offer.ID)
			continue
		}
		available_seats := uint(offer.AvailableSeats)
		var total_price float64 = 0.0
		selected_requests := make([]*models.PassengerRequest, 0)
		for _, request := range passengerRequests {
			if request.SeatsRequired <= available_seats {
				total_price += float64(offer.PricePerSeat) * float64(request.SeatsRequired)
				available_seats -= request.SeatsRequired
				selected_requests = append(selected_requests, &request)
			}
		}
		if len(selected_requests) == 0 {
			continue
		}

		err := db.Transaction(func(tx *gorm.DB) error {

			offerTime := time.Time(offer.Time)
			// fmt.Println(offerTime)
			start_time := time.Date(now.Year(), now.Month(), now.Day(), offerTime.Hour(), offerTime.Minute(), offerTime.Second(), 0, now.Location())
			// fmt.Println(start_time)
			trip := models.Trip{
				DriverID:           offer.DriverID,
				PathID:             offer.PathID,
				CarType:            offer.Vehicle.VehicleType,
				DriverVehicleID:    offer.VehicleID,
				Capacity:           int(available_seats),
				Status:             "booked",
				ScheduledStartTime: start_time,
				Amount:             total_price,
				// Type:               "daily" or "package",
			}
			fmt.Println(trip.ScheduledStartTime)
			//save trip
			if err := tx.Create(&trip).Error; err != nil {
				return err
			}
			// fmt.Println("created trip", trip.CarType, "with amount", trip.Amount)
			var path *models.Path
			path, err := utils.GetPathWithOrderedLocations(tx, offer.PathID)
			if err != nil {
				return fmt.Errorf("failed to get path locations: %w", err)
			}

			if err := SendNotification(tx, offer.DriverID,
				fmt.Sprintf("มีคำขอจับคู่กับ package ของผู้โดยสาร เส้นทางเริ่มต้นที่: %s ถึงที่: %s เวลาออกเดินทาง %s",
					path.Locations[0].Name,
					path.Locations[len(path.Locations)-1].Name,
					trip.ScheduledStartTime.Format("15:04")), "inform", &trip.ID); err != nil {
				return fmt.Errorf("failed to send notification to driver: %w", err)
			}

			for _, req := range selected_requests {
				reservation := models.Reservation{
					TripID:            trip.ID,
					PassengerID:       req.PassengerID,
					Status:            "confirmed",
					EscrowStatus:      "pending",
					Amount:            float64(offer.PricePerSeat) * float64(req.SeatsRequired),
					Seats:             int(req.SeatsRequired),
					PickupLocationID:  req.PickupLocationID,
					DropoffLocationID: req.DropoffLocationID,
					// DailyPackageID:    &req.ID, // ไม่ work รอแก้ไข
				}
				// fmt.Println("created reservation for request ID:", reservation.DailyPackageID, "with req ID", req.ID)

				// save reservation
				if err := tx.Create(&reservation).Error; err != nil {
					return err
				}

				if err := SendNotification(tx, req.PassengerID,
					fmt.Sprintf("คำขอของคุณได้รับการจับคู่แล้ว จุดรับ: %s จุดส่ง: %s เวลาออกเดินทาง: %s",
						req.PickupLocation.Name,
						req.DropoffLocation.Name,
						req.Time), "inform", &reservation.ID); err != nil {
					return err
				}

				// update request status
				if err := tx.Model(&models.PassengerRequest{}).Where("id = ?", req.ID).Update("status", true).Error; err != nil {
					return err
				}
			}
			// update offer status
			if err := tx.Model(&models.DriverOffer{}).Where("id = ?", offer.ID).Update("status", true).Error; err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			fmt.Println("Transaction failed:", err)
		} else {
			// fmt.Println("Transaction succeeded for offer ID:", offer.ID)
		}
	}
}

// This function will be executed in 0:00 AM every day to reset the status of daily packages
func ResetPackageStatus(db *gorm.DB) {
	// Wait for any running MatchOfferWithRequest to complete
	matcherMutex.Lock()
	defer matcherMutex.Unlock()

	// Vehicle type to refund amount mapping (like Python dict)
	refundAmounts := map[string]int64{
		"car":        33,
		"suv":        58,
		"van":        70,
		"motorcycle": 21,
		"truck":      80,
	}

	// Reset driver offers
	if err := db.Model(&models.DriverOffer{}).Where("status = ?", true).Update("status", false).Error; err != nil {
		fmt.Println("Error resetting driver offer status:", err)
	}
	fmt.Println("CRON JOB: Daily Drivers package status reset complete.")

	fmt.Println("CRON JOB: Resetting daily package status and refunding passengers...")

	// Fetch requests with status = false to refund
	var requestsToRefund []models.PassengerRequest
	if err := db.Where("status = ?", false).Find(&requestsToRefund).Error; err != nil {
		fmt.Println("Error fetching passenger requests to refund:", err)
	} else {
		// Process refunds for requests with status = false
		for _, request := range requestsToRefund {
			// Get refund amount based on vehicle type
			refundAmount, exists := refundAmounts[request.VehicleType]
			if !exists {
				// Default refund if vehicle type not in map
				refundAmount = 50
				fmt.Printf("Warning: Unknown vehicle type '%s', using default refund amount\n", request.VehicleType)
			}

			// Use transaction for refund and notification
			err := db.Transaction(func(tx *gorm.DB) error {
				// Update user balance
				if err := tx.Model(&models.User{}).Where("id = ?", request.PassengerID).
					UpdateColumn("balance", gorm.Expr("balance + ?", refundAmount)).Error; err != nil {
					return err
				}

				// Send notification to passenger
				notificationTitle := fmt.Sprintf("คืนเงิน %d บาท เนื่องจากไม่มีจับคู่กับคำขอของคุณ (Refund %d THB - No driver matched your request)", refundAmount, refundAmount)
				if err := SendNotification(tx, request.PassengerID, notificationTitle, "inform", nil); err != nil {
					return err
				}

				return nil
			})

			if err != nil {
				fmt.Printf("Error refunding passenger ID %d: %v\n", request.PassengerID, err)
			} else {
				fmt.Printf("Refunded %d to passenger ID %d for %s vehicle (unmatched request)\n", refundAmount, request.PassengerID, request.VehicleType)
			}
		}
	}

	// Reset status from true to false for matched requests (no refund)
	if err := db.Model(&models.PassengerRequest{}).Where("status = ?", true).Update("status", false).Error; err != nil {
		fmt.Println("Error resetting matched passenger request status:", err)
	} else {
		fmt.Println("CRON JOB: Matched passenger requests reset to false (no refund).")
	}

	fmt.Println("CRON JOB: Daily Passengers package status reset and refunds complete.")
}

// Delete old offers and requests (more than 1 month)
func CleanOldPackages(db *gorm.DB) {
	matcherMutex.Lock()
	defer matcherMutex.Unlock()

	fmt.Println("CRON JOB: Cleaning old daily packages...")
	now := time.Now()
	if err := db.Where("expires_at < ?", now).Delete(&models.PassengerRequest{}).Error; err != nil {
		fmt.Println("Error cleaning old passenger requests:", err)
	}
	if err := db.Where("expires_at < ?", now).Delete(&models.DriverOffer{}).Error; err != nil {
		fmt.Println("Error cleaning old driver offers:", err)
	}
	fmt.Println("CRON JOB: Old daily packages cleaned.")
}
