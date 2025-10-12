package services

// import (
// 	"Softdev_Backend/models"
// 	"fmt"
// 	"time"
// 	"gorm.io/gorm"
// )

// func MatchDeclarativeTrips(db *gorm.DB) {
// 	fmt.Println("CRON JOB: Starting daily declarative trip matching...")
// 	tomorrow := time.Now().Add(24 * time.Hour)
// 	tomorrowStr := tomorrow.Format("2006-01-02")

// 	var passengerRequests []models.PassengerRequest
// 	db.Where("status = ? AND DATE(request_date) = ?", "pending", tomorrowStr).Find(&passengerRequests)

// 	var driverOffers []models.DriverOffer
// 	db.Preload("Path.Locations").Preload("Vehicle").Preload("Driver").
// 		Where("status = ? AND available_seats > 0 AND DATE(offer_date) = ?", "open", tomorrowStr).
// 		Find(&driverOffers)

// 	if len(passengerRequests) == 0 || len(driverOffers) == 0 {
// 		fmt.Println("CRON JOB: No requests or offers to match.")
// 		return
// 	}

// 	for i := range passengerRequests {
// 		req := &passengerRequests[i]

// 		for j := range driverOffers {
// 			offer := &driverOffers[j]

// 			isPathMatch := checkPathCoverage(offer.Path.Locations, req.PickupLocationID, req.DropoffLocationID)
// 			isTimeMatch := checkTimeOverlap(offer.DepartureTime, req.DesiredTimeStart, req.DesiredTimeEnd)
// 			isSeatMatch := offer.AvailableSeats >= req.SeatsRequired

// 			if isPathMatch && isTimeMatch && isSeatMatch {
// 				fmt.Printf("Found a match! Passenger Request %d with Driver Offer %d\n", req.ID, offer.ID)

// 				err := db.Transaction(func(tx *gorm.DB) error {
// 					totalPrice := offer.PricePerSeat * float64(req.SeatsRequired)

// 					var passenger models.User
// 					if err := tx.First(&passenger, req.PassengerID).Error; err != nil { return err }
// 					if float64(passenger.Balance) < totalPrice {
// 						return fmt.Errorf("passenger %d has insufficient balance", passenger.ID)
// 					}
// 					passenger.Balance -= int64(totalPrice)
// 					if err := tx.Save(&passenger).Error; err != nil { return err }

// 					departure, _ := time.Parse("15:04", offer.DepartureTime)
// 					scheduledStartTime := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), departure.Hour(), departure.Minute(), 0, 0, time.Local)

// 					trip := models.Trip{
// 						DriverID:           offer.Driver.UserID,
// 						PathID:             offer.PathID,
// 						CarType:            offer.Vehicle.VehicleType,
// 						Capacity:           offer.AvailableSeats - req.SeatsRequired,
// 						Status:             "booked",
// 						ScheduledStartTime: scheduledStartTime,
// 						Amount:             totalPrice,
// 					}
// 					if err := tx.Create(&trip).Error; err != nil { return err }

// 					reservation := models.Reservation{
// 						TripID:            trip.ID,
// 						PassengerID:       req.PassengerID,
// 						Status:            "confirmed",
// 						EscrowStatus:      "pending",
// 						Amount:            totalPrice,
// 						Seats:             req.SeatsRequired,
// 						DropoffLocationID: req.DropoffLocationID,
// 					}
// 					if err := tx.Create(&reservation).Error; err != nil { return err }

// 					req.Status = "matched"
// 					req.ResultingTripID = &trip.ID
// 					if err := tx.Save(req).Error; err != nil { return err }

// 					offer.AvailableSeats -= req.SeatsRequired
// 					if offer.AvailableSeats == 0 {
// 						offer.Status = "full"
// 					}
// 					return tx.Save(offer).Error
// 				})

// 				if err == nil {
// 					// TODO: ส่ง Notification
// 					break
// 				} else {
// 					fmt.Printf("Error processing match for Passenger %d: %v\n", req.PassengerID, err)
// 				}
// 			}
// 		}
// 	}
// 	fmt.Println("CRON JOB: Finished matching.")
// }

// func checkPathCoverage(pathLocations []*models.Location, pickupID, dropoffID uint) bool {
// 	pickupIndex := -1
// 	dropoffIndex := -1

// 	for i, loc := range pathLocations {
// 		if loc.ID == pickupID { pickupIndex = i }
// 		if loc.ID == dropoffID { dropoffIndex = i }
// 	}
// 	return pickupIndex != -1 && dropoffIndex != -1 && pickupIndex < dropoffIndex
// }

// func checkTimeOverlap(offerTimeStr, startTimeStr, endTimeStr string) bool {
// 	layout := "15:04"
// 	offerTime, err1 := time.Parse(layout, offerTimeStr)
// 	startTime, err2 := time.Parse(layout, startTimeStr)
// 	endTime, err3 := time.Parse(layout, endTimeStr)

// 	if err1 != nil || err2 != nil || err3 != nil { return false }
// 	return !offerTime.Before(startTime) && !offerTime.After(endTime)
// }
