package controllers

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"
	"Softdev_Backend/services"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	// "strconv"

	"math"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"encoding/json"

	"github.com/hibiken/asynq"
)

var validate = validator.New()

type ReviewRequest struct {
	Score   uint   `json:"score"`
	Comment string `json:"comment"`
}

type LocationRequest struct {
	Name string  `json:"name" validate:"required"`
	Lat  float64 `json:"lat" validate:"required"`
	Lng  float64 `json:"lng" validate:"required"`
}

type TripCreationRequest struct {
	PathName           string    `json:"path_name"`
	LocationIDs        []uint    `json:"location_ids" validate:"required,min=2"`
	ScheduledStartTime time.Time `json:"scheduled_start_time" validate:"required"`
	VehicleID          uint      `json:"vehicle_id" validate:"required"`
	AvailableSeats     int       `json:"available_seats,omitempty"`
}

type DriverConfirmationRequest struct {
	Action string `json:"action" example:"confirm" enums:"confirm,reject" validate:"required,oneof=confirm reject"`
}

type ConfirmationResponse struct {
	Message       string `json:"message" example:"Reservation confirmed successfully."`
	ReservationID int    `json:"reservation_id" example:"12"`
	Status        string `json:"status" example:"confirmed"`
	Action        string `json:"action" example:"confirm"`
}
type LocationConfirmationRequest struct {
	CurrentLat float64 `json:"current_lat" validate:"required,min=-90,max=90"`
	CurrentLng float64 `json:"current_lng" validate:"required,min=-180,max=180"`
}

type LocationConfirmationByIDRequest struct {
	CurrentLocationID uint `json:"current_location_id" example:"45"`
}

type FindAndJoinTripResponse struct {
	Message     string                    `json:"message" example:"Successfully found a trip! Waiting for driver confirmation."`
	Reservation models.ReservationSwagger `json:"reservation"`
}

type EstimateTripPriceRequest struct {
	PickupLocationID  uint   `json:"pickup_location_id" example:"1"`
	DropoffLocationID uint   `json:"dropoff_location_id" example:"2"`
	SeatsRequired     int    `json:"seats_required" example:"1"`
	VehicleType       string `json:"vehicle_type" example:"car"`
	TripType          string `json:"trip_type"`
}

type EstimateTripPriceSwagger struct {
	DistanceKm     string  `json:"distance_km" example:"4.32"`
	VehicleType    string  `json:"vehicle_type" example:"car"`
	RatePerKm      float64 `json:"rate_per_km" example:"10"`
	BaseFare       float64 `json:"base_fare" example:"20"`
	Seats          int     `json:"seats" example:"1"`
	EstimatedPrice string  `json:"estimated_price" example:"63.20"`
	Message        string  `json:"message" example:"Estimated price for your selected trip."`
}

type TripStatusDetail struct {
	ID                 uint      `json:"id" example:"15"`
	Status             string    `json:"status" example:"in_progress"`
	DriverID           uint      `json:"driver_id" example:"3"`
	ScheduledStartTime time.Time `json:"scheduled_start_time" example:"2025-10-11T14:30:00Z"`
}

type TripStatusResponse struct {
	Message string           `json:"message" example:"Trip started successfully!"`
	Trip    TripStatusDetail `json:"trip"`
}

type CancelTripResponse struct {
	Message            string `json:"message" example:"The trip has been successfully cancelled. All passengers have been notified and refunded."`
	RefundedPassengers int    `json:"refunded_passengers" example:"3"`
	PenaltyApplied     bool   `json:"penalty_applied" example:"true"`
}

type TripDetailResponse struct {
	ID                 uint                         `json:"id"`
	Driver             *models.UserSwagger          `json:"driver"`
	Path               *models.PathSwagger          `json:"path"`
	DriverVehicle      *models.DriverVehicleSwagger `json:"driver_vehicle"`
	Amount             float64                      `json:"amount"`
	Status             string                       `json:"status"`
	CarType            string                       `json:"car_type"`
	Capacity           int                          `json:"capacity"`
	DistanceKm         float64                      `json:"distance_km"`
	DurationSec        int                          `json:"duration_sec"`
	ScheduledStartTime time.Time                    `json:"scheduled_start_time"`
	DriverProfile      string                       `json:"driver_profile_picture_url,omitempty"`
	Reservations       []struct {
		models.ReservationSwagger
		PickupLocationID  uint                     `json:"pickup_location_id"`
		DropoffLocationID uint                     `json:"dropoff_location_id"`
		PickupLocation    models.LocationSwagger   `json:"pickup_location"`
		DropoffLocation   models.LocationSwagger   `json:"dropoff_location"`
		RouteLocations    []models.LocationSwagger `json:"route_locations"`
		PassengerProfile  string                   `json:"passenger_profile_picture_url,omitempty"`
	} `json:"reservations"`
	TripType string `json:"trip_type"`
}

type MyReservationResponse struct {
	ID                 uint       `json:"id"`
	TripID             uint       `json:"trip_id"`
	Status             string     `json:"status"`
	EscrowStatus       string     `json:"escrow_status"`
	Seats              int        `json:"seats"`
	Amount             float64    `json:"amount"`
	ScheduledStartTime *time.Time `json:"scheduled_start_time,omitempty"`
	PickupLocationID   uint       `json:"pickup_location_id"`
	DropoffLocationID  uint       `json:"dropoff_location_id"`
	PassengerProfile   string     `json:"passenger_profile_picture_url,omitempty"`
	DriverProfile      string     `json:"driver_profile_picture_url,omitempty"`

	Passenger       *models.UserSwagger          `json:"passenger,omitempty"`
	Driver          *models.UserSwagger          `json:"driver,omitempty"`
	Vehicle         *models.DriverVehicleSwagger `json:"vehicle,omitempty"`
	PickupLocation  *models.LocationSwagger      `json:"pickup_location,omitempty"`
	DropoffLocation *models.LocationSwagger      `json:"dropoff_location,omitempty"`
	TripType        string                       `json:"trip_type"`

	TripStatus string `json:"trip_status"`
	TripPath   *models.PathSwagger `json:"trip_path"`
}

// CreateTrip godoc
// @Summary      Create a new trip
// @Description  Allows a driver to create a new trip with vehicle, path, and timing info
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        trip  body      TripCreationRequest  true  "Trip creation details"
// @Success      201   {object}  models.TripSwagger          "Created trip details"
// @Failure      400   {object}  ErrorResponse               "Invalid input"
// @Failure      401   {object}  ErrorResponse               "Unauthorized"
// @Failure      403   {object}  ErrorResponse               "Forbidden"
// @Failure      404   {object}  ErrorResponse               "Not found"
// @Failure      500   {object}  ErrorResponse               "Internal server error"
// @Router       /trips/create [post]
func CreateTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var req TripCreationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}

		if len(req.LocationIDs) < 2 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "A trip must have at least a start and an end location"})
		}

		if req.ScheduledStartTime.Before(time.Now().Add(30 * time.Minute)) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Scheduled start time must be at least 30 minutes from now"})
		}

		var trip models.Trip

		err := db.Transaction(func(tx *gorm.DB) error {
			var driver models.Driver
			if err := tx.First(&driver, "user_id = ?", userID).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return errors.New("forbidden: user is not a driver")
				}
				return errors.New("database error while finding driver")
			}

			var selectedVehicle models.DriverVehicle
			if err := tx.First(&selectedVehicle, req.VehicleID).Error; err != nil {
				if err == gorm.ErrRecordNotFound {
					return errors.New("vehicle not found")
				}
				return errors.New("database error while finding vehicle")
			}

			if selectedVehicle.DriverID != driver.ID {
				return errors.New("unauthorized: this vehicle does not belong to you")
			}

			var tripCapacity int
			if req.AvailableSeats > 0 {
				if req.AvailableSeats > selectedVehicle.Seats {
					return errors.New("available seats cannot exceed the vehicle's maximum capacity")
				}
				tripCapacity = req.AvailableSeats
			} else {
				tripCapacity = selectedVehicle.Seats
			}

			var selectedLocations []*models.Location
			if err := tx.Where("id IN ?", req.LocationIDs).Find(&selectedLocations).Error; err != nil {
				return errors.New("failed to retrieve selected locations")
			}
			if len(selectedLocations) != len(req.LocationIDs) {
				return errors.New("one or more selected locations were not found")
			}

			orderedLocations := make([]*models.Location, len(req.LocationIDs))
			locationMap := make(map[uint]*models.Location)
			for _, loc := range selectedLocations {
				locationMap[loc.ID] = loc
			}
			for i, locID := range req.LocationIDs {
				if loc, ok := locationMap[locID]; ok {
					orderedLocations[i] = loc
				} else {
					return fmt.Errorf("location with ID %d not found after query", locID)
				}
			}

			pathName := req.PathName
			if pathName == "" {
				pathName = fmt.Sprintf("Path from %s to %s", orderedLocations[0].Name, orderedLocations[len(orderedLocations)-1].Name)
			}
			newPath := models.Path{
				Name:      pathName,
				Locations: orderedLocations,
				DriverID:  &userID,
			}
			if err := tx.Create(&newPath).Error; err != nil {
				return errors.New("failed to create path")
			}

			startLoc := orderedLocations[0]
			endLoc := orderedLocations[len(orderedLocations)-1]
			distance := Haversine(startLoc.Lat, startLoc.Lng, endLoc.Lat, endLoc.Lng)

			ratePerKm := 10.0
			switch selectedVehicle.VehicleType {
			case "motorcycle":
				ratePerKm = 5.0
			case "car":
				ratePerKm = 10.0
			case "suv":
				ratePerKm = 15.0
			}

			amount := distance*ratePerKm + 20

			trip = models.Trip{
				DriverID:           userID,
				PathID:             newPath.ID,
				DriverVehicleID:    selectedVehicle.ID,
				CarType:            selectedVehicle.VehicleType,
				Capacity:           tripCapacity,
				Amount:             math.Round(amount*100) / 100,
				Status:             "available",
				DistanceKm:         math.Round(distance*100) / 100,
				DurationSec:        int(distance / 50 * 3600),
				ScheduledStartTime: req.ScheduledStartTime,
			}

			if err := tx.Create(&trip).Error; err != nil {
				return errors.New("failed to create the final trip record")
			}

			return nil
		})

		if err != nil {
			switch err.Error() {
			case "forbidden: user is not a driver":
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": err.Error()})
			case "unauthorized: this vehicle does not belong to you":
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			case "vehicle not found", "one or more selected locations were not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "available seats cannot exceed the vehicle's maximum capacity":
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		var resultTrip models.Trip
		if err := db.Preload("Path.Locations").
			Preload("Driver").
			Preload("Path.Driver").
			Preload("DriverVehicle").
			Preload("DriverVehicle.Driver").
			Preload("Reservations").
			First(&resultTrip, trip.ID).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve the created trip for display"})
		}

		tripSwagger := MapTripToSwagger(resultTrip)
		return c.Status(fiber.StatusCreated).JSON(tripSwagger)
	}
}

// Helper functions to map models to Swagger structs

func mapUserToSwagger(u *models.User) *models.UserSwagger {
	if u == nil || u.ID == 0 {
		return nil
	}
	return &models.UserSwagger{
		ID:      u.ID,
		Name:    u.Name,
		Email:   u.Email,
		Balance: float64(u.Balance),
		Role:    string(u.Role),
	}
}

func mapLocationsToSwagger(locs []*models.Location) []models.LocationSwagger {
	if len(locs) == 0 {
		return nil
	}
	res := make([]models.LocationSwagger, len(locs))
	for i, loc := range locs {
		if loc == nil {
			res[i] = models.LocationSwagger{}
			continue
		}
		res[i] = models.LocationSwagger{
			ID:   loc.ID,
			Name: loc.Name,
			Lat:  loc.Lat,
			Lng:  loc.Lng,
		}
	}
	return res
}

func mapDriverVehicleToSwagger(dv *models.DriverVehicle) *models.DriverVehicleSwagger {
	if dv == nil || dv.ID == 0 {
		return nil
	}
	return &models.DriverVehicleSwagger{
		ID:           dv.ID,
		VehicleType:  dv.VehicleType,
		ModelVehicle: dv.ModelVehicle,
		LicensePlate: dv.LicensePlate,
		Seats:        dv.Seats,
		DriverID:     dv.DriverID,
	}
}

func mapReservationsToSwagger(reservations []models.Reservation) []models.ReservationSwagger {
	if len(reservations) == 0 {
		return nil
	}
	result := make([]models.ReservationSwagger, len(reservations))
	for i, r := range reservations {
		var dropoff *models.LocationSwagger
		if r.DropoffLocation.ID != 0 {
			dropoff = &models.LocationSwagger{
				ID:   r.DropoffLocation.ID,
				Name: r.DropoffLocation.Name,
				Lat:  r.DropoffLocation.Lat,
				Lng:  r.DropoffLocation.Lng,
			}
		}

		var passengerVal *models.UserSwagger
		if p := mapUserToSwagger(&r.Passenger); p != nil {
			passengerVal = p
		}

		var dropoffVal models.LocationSwagger
		if dropoff != nil {
			dropoffVal = *dropoff
		}

		result[i] = models.ReservationSwagger{
			ID:              r.ID,
			PassengerID:     r.PassengerID,
			Status:          r.Status,
			Seats:           r.Seats,
			Amount:          r.Amount,
			Passenger:       passengerVal,
			DropoffLocation: dropoffVal,
		}
	}
	return result
}

func MapTripToSwagger(trip models.Trip) models.TripSwagger {
	return models.TripSwagger{
		ID:     trip.ID,
		Driver: mapUserToSwagger(&trip.Driver),
		Path: &models.PathSwagger{
			ID:        trip.Path.ID,
			Name:      trip.Path.Name,
			Locations: mapLocationsToSwagger(trip.Path.Locations),
		},
		DriverVehicle:      mapDriverVehicleToSwagger(&trip.DriverVehicle),
		Amount:             trip.Amount,
		Status:             trip.Status,
		CarType:            trip.CarType,
		Capacity:           trip.Capacity,
		DistanceKm:         trip.DistanceKm,
		DurationSec:        trip.DurationSec,
		ScheduledStartTime: trip.ScheduledStartTime,
		TripType:           trip.TripType,
		Reservations:       mapReservationsToSwagger(trip.Reservations),
	}
}

// GetAllLocations godoc
// @Summary      Get all locations
// @Description  Retrieves a list of all available locations
// @Tags         Locations
// @Produce      json
// @Success      200  {array}   models.LocationSwagger  "List of locations"
// @Failure      500  {object}  ErrorResponse          "Internal server error"
// @Router       /locations [get]
func GetAllLocations(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var locations []*models.Location
		if err := db.Find(&locations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve locations"})
		}
		return c.JSON(mapLocationsToSwagger(locations))
	}
}

// GetAllTrips godoc
// @Summary      Get all trips
// @Description  Retrieves all trips with path, driver, vehicle, and reservations info
// @Tags         Trips
// @Produce      json
// @Success      200  {array}   models.TripSwagger  "List of trips"
// @Failure      500  {object}  ErrorResponse      "Internal server error"
// @Router       /trips/view [get]
func GetALLTrips(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var trips []models.Trip
		if err := db.Preload("Path.Locations").
			Preload("Path.Driver").
			Preload("Driver").
			Preload("DriverVehicle").
			Preload("DriverVehicle.Driver").
			Preload("Reservations").
			Find(&trips).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Database error"})
		}

		tripsSwagger := make([]models.TripSwagger, len(trips))
		for i, trip := range trips {
			tripsSwagger[i] = MapTripToSwagger(trip)
		}

		return c.JSON(tripsSwagger)
	}
}

// GetTripByID godoc
// @Summary      Get trip by ID
// @Description  Retrieve detailed info of a trip by its ID
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "Trip ID"
// @Success      200  {object}  TripDetailResponse  "Trip details"
// @Failure      400  {object}  ErrorResponse      "Invalid trip ID"
// @Failure      403  {object}  map[string]interface{} "Unauthorized access to this trip"
// @Failure      404  {object}  ErrorResponse      "Trip not found"
// @Failure      500  {object}  ErrorResponse      "Internal server error"
// @Router       /trips/view/{id} [get]
func GetTripByID(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		idStr := c.Params("id")
		tripID, err := strconv.Atoi(idStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		userID := c.Locals("user_id").(uint)

		var trip models.Trip
		err = db.
			Preload("Path", func(tx *gorm.DB) *gorm.DB {
				return tx.
					Preload("PathLocations", func(tx2 *gorm.DB) *gorm.DB {
						return tx2.Order("order_no ASC")
					}).
					Preload("PathLocations.Location")
			}).
			Preload("Driver").
			Preload("DriverVehicle.Driver").
			Preload("Reservations", func(db *gorm.DB) *gorm.DB {
				return db.Preload("Passenger")
			}).
			First(&trip, tripID).Error

		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Trip not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error: " + err.Error()})
		}

		if trip.DriverID != userID {
			authorized := false
			for _, res := range trip.Reservations {
				if res.PassengerID == userID {
					authorized = true
					break
				}
			}
			if !authorized {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "You are not authorized to view this trip"})
			}
		}

		if trip.Path.ID != 0 && len(trip.Path.PathLocations) > 0 {
			ordered := make([]*models.Location, 0, len(trip.Path.PathLocations))
			for i := range trip.Path.PathLocations {
				pl := trip.Path.PathLocations[i]
				loc := pl.Location
				locCopy := loc
				ordered = append(ordered, &locCopy)
			}
			trip.Path.Locations = ordered
		}

		tripSwagger := MapTripToSwagger(trip)

		resSwaggerByID := make(map[uint]models.ReservationSwagger)
		for _, rs := range tripSwagger.Reservations {
			resSwaggerByID[rs.ID] = rs
		}

		idxByID := make(map[uint]int)
		for i, loc := range tripSwagger.Path.Locations {
			idxByID[loc.ID] = i
		}

		resp := TripDetailResponse{
			ID:                 tripSwagger.ID,
			Driver:             tripSwagger.Driver,
			DriverProfile:      trip.Driver.ProfilePicture,
			Path:               tripSwagger.Path,
			DriverVehicle:      tripSwagger.DriverVehicle,
			Amount:             tripSwagger.Amount,
			Status:             tripSwagger.Status,
			CarType:            tripSwagger.CarType,
			Capacity:           tripSwagger.Capacity,
			DistanceKm:         tripSwagger.DistanceKm,
			DurationSec:        tripSwagger.DurationSec,
			ScheduledStartTime: tripSwagger.ScheduledStartTime,
			TripType:           tripSwagger.TripType,
		}

		for _, r := range trip.Reservations {
			base, ok := resSwaggerByID[r.ID]
			if !ok {
				base = models.ReservationSwagger{ID: r.ID}
			}

			pIdx, pOK := idxByID[r.PickupLocationID]
			dIdx, dOK := idxByID[r.DropoffLocationID]

			var pickupObj, dropoffObj models.LocationSwagger
			if pOK {
				pickupObj = tripSwagger.Path.Locations[pIdx]
			}
			if dOK {
				dropoffObj = tripSwagger.Path.Locations[dIdx]
			}

			routeSeg := make([]models.LocationSwagger, 0)
			if pOK && dOK {
				if pIdx <= dIdx {
					for i := pIdx; i <= dIdx; i++ {
						routeSeg = append(routeSeg, tripSwagger.Path.Locations[i])
					}
				} else {
					for i := pIdx; i >= dIdx; i-- {
						routeSeg = append(routeSeg, tripSwagger.Path.Locations[i])
					}
				}
			}

			resOut := struct {
				models.ReservationSwagger
				PickupLocationID  uint                     `json:"pickup_location_id"`
				DropoffLocationID uint                     `json:"dropoff_location_id"`
				PickupLocation    models.LocationSwagger   `json:"pickup_location"`
				DropoffLocation   models.LocationSwagger   `json:"dropoff_location"`
				RouteLocations    []models.LocationSwagger `json:"route_locations"`
				PassengerProfile  string                   `json:"passenger_profile_picture_url,omitempty"`
			}{
				ReservationSwagger: base,
				PickupLocationID:   r.PickupLocationID,
				DropoffLocationID:  r.DropoffLocationID,
				PickupLocation:     pickupObj,
				DropoffLocation:    dropoffObj,
				RouteLocations:     routeSeg,
				PassengerProfile:   r.Passenger.ProfilePicture,
			}

			resp.Reservations = append(resp.Reservations, resOut)
		}

		return c.JSON(resp)
	}
}

// GetLocationsByIDs godoc
// @Summary      Get multiple locations by IDs
// @Description  Retrieve multiple locations by comma-separated IDs
// @Tags         Locations
// @Accept       json
// @Produce      json
// @Param        ids query string true "Comma-separated location IDs (e.g. 1,2,3)"
// @Success      200 {array} models.LocationSwagger "List of locations"
// @Failure      400 {object} map[string]interface{} "Invalid query"
// @Failure      500 {object} map[string]interface{} "Internal server error"
// @Router       /locations/list [get]
func GetLocationsByIDs(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		idsParam := c.Query("ids")
		if idsParam == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Missing ids parameter"})
		}

		idList := strings.Split(idsParam, ",")
		var locations []models.Location
		if err := db.Where("id IN ?", idList).Find(&locations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		return c.JSON(locations)
	}
}

// GetTripsByStatus godoc
// @Summary      Get trips optionally filtered by status
// @Description  Retrieve trips, optionally filtered by status (e.g., available, completed)
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        status   query      string  false  "Trip status"
// @Success      200  {array}   models.TripSwagger  "List of trips"
// @Failure      500  {object}  ErrorResponse       "Database error"
// @Router       /trips/view/status [get]
func GetTripsByStatus(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		status := c.Query("status")

		var trips []models.Trip

		query := db.
			Preload("Path.Locations").
			Preload("Driver").
			Preload("DriverVehicle").
			Preload("Reservations.Passenger").
			Preload("Reservations.DropoffLocation")

		query = query.Joins("LEFT JOIN reservations ON reservations.trip_id = trips.id").
			Where("trips.driver_id = ? OR reservations.passenger_id = ?", userID, userID)

		if status != "" {
			query = query.Where("trips.status = ?", status)
		}

		if err := query.Distinct().Find(&trips).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
		}

		swaggerTrips := make([]models.TripSwagger, len(trips))
		for i, t := range trips {
			swaggerTrips[i] = MapTripToSwagger(t)
		}

		return c.JSON(swaggerTrips)
	}
}

func GetReservationsByTripID(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tripIDStr := c.Params("id")
		tripID, err := strconv.Atoi(tripIDStr)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}
		var reservations []models.Reservation
		if err := db.Preload("Passenger").Preload("DropoffLocation").Where("trip_id = ?", tripID).Find(&reservations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
		}

		return c.JSON(reservations)
	}
}

// @Summady      Get User Reservations
// @Description  Retrieve all reservations related to the logged-in user (as passenger or driver)
// @Tags         Reservations
// @Accept       json
// @Produce      json
// @Param        status query string false "Filter by reservation status (e.g. confirmed, completed, cancelled)"
// @Success      200 {array} MyReservationResponse "List of user reservations"
// @Failure      401 {object} map[string]string "Unauthorized"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /reservations/history [get]
func GetMyReservations(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)
		status := c.Query("status")

		var reservations []models.Reservation

		query := db.
			Preload("Trip").
			Preload("Trip.Driver").
			Preload("Trip.DriverVehicle").
			Preload("Trip.Path").
			Preload("Trip.Path.Locations").
			Preload("PickupLocation").
			Preload("DropoffLocation").
			Preload("Passenger").
			Joins("JOIN trips ON trips.id = reservations.trip_id").
			Where("reservations.passenger_id = ? OR trips.driver_id = ?", userID, userID)

		if status != "" {
			query = query.Where("reservations.status = ?", status)
		}

		if err := query.Order("reservations.created_at DESC").Find(&reservations).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to load reservations",
			})
		}

		result := make([]MyReservationResponse, len(reservations))
		for i, r := range reservations {
			res := MyReservationResponse{
				ID:                 r.ID,
				TripID:             r.TripID,
				Status:             r.Status,
				EscrowStatus:       r.EscrowStatus,
				Seats:              r.Seats,
				Amount:             r.Amount,
				ScheduledStartTime: &r.Trip.ScheduledStartTime,
				PickupLocationID:   r.PickupLocationID,
				DropoffLocationID:  r.DropoffLocationID,
				TripType:           r.Trip.TripType,

				PassengerProfile: r.Passenger.ProfilePicture,
				DriverProfile:    r.Trip.Driver.ProfilePicture,

				TripStatus: r.Trip.Status,
			}

			if r.Passenger.ID != 0 {
				res.Passenger = &models.UserSwagger{
					ID:    r.Passenger.ID,
					Name:  r.Passenger.Name,
					Email: r.Passenger.Email,
				}
			}

			if r.Trip.Driver.ID != 0 {
				res.Driver = &models.UserSwagger{
					ID:    r.Trip.Driver.ID,
					Name:  r.Trip.Driver.Name,
					Email: r.Trip.Driver.Email,
				}
			}

			if r.Trip.DriverVehicle.ID != 0 {
				res.Vehicle = &models.DriverVehicleSwagger{
					ID:           r.Trip.DriverVehicle.ID,
					VehicleType:  r.Trip.DriverVehicle.VehicleType,
					ModelVehicle: r.Trip.DriverVehicle.ModelVehicle,
					LicensePlate: r.Trip.DriverVehicle.LicensePlate,
					Seats:        r.Trip.DriverVehicle.Seats,
				}
			}

			res.PickupLocation = &models.LocationSwagger{
				ID:   r.PickupLocation.ID,
				Name: r.PickupLocation.Name,
				Lat:  r.PickupLocation.Lat,
				Lng:  r.PickupLocation.Lng,
			}
			res.DropoffLocation = &models.LocationSwagger{
				ID:   r.DropoffLocation.ID,
				Name: r.DropoffLocation.Name,
				Lat:  r.DropoffLocation.Lat,
				Lng:  r.DropoffLocation.Lng,
			}
			
		if r.Trip.Path.ID != 0 {
				res.TripPath = &models.PathSwagger{
					ID:        r.Trip.Path.ID,
					Name:      r.Trip.Path.Name,
					Locations: mapLocationsToSwagger(r.Trip.Path.Locations),
				}
			}

			result[i] = res
		}

		return c.JSON(result)
	}
}

// @Summary      Estimate Trip Price
// @Description  Calculates an estimated fare for a trip based on pickup, dropoff, vehicle type, and seat count.
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        request body EstimateTripPriceRequest true "Trip Price Estimation Request (trip_type: normal|instant)"
// @Success      200 {object} EstimateTripPriceSwagger "Estimated trip price details"
// @Failure      400 {object} map[string]interface{} "Invalid input or validation failed"
// @Failure      404 {object} map[string]interface{} "Location not found"
// @Router       /trips/estimate [post]
func EstimateTripPrice(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var req EstimateTripPriceRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
		}

		if req.TripType == "" {
			req.TripType = "normal"
		}
		if req.SeatsRequired == 0 {
			req.SeatsRequired = 1
		}

		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
		}

		var pickupLoc, dropoffLoc models.Location
		if err := db.First(&pickupLoc, req.PickupLocationID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "pickup location not found"})
		}
		if err := db.First(&dropoffLoc, req.DropoffLocationID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "dropoff location not found"})
		}

		distance := Haversine(pickupLoc.Lat, pickupLoc.Lng, dropoffLoc.Lat, dropoffLoc.Lng)

		var ratePerKm float64
		switch req.VehicleType {
		case "motorcycle":
			ratePerKm = 5.0
		case "car":
			ratePerKm = 10.0
		case "suv":
			ratePerKm = 15.0
		default:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid vehicle type"})
		}

		const baseFare = 20.0
		basePrice := baseFare + (distance * ratePerKm)

		var totalAmount float64

		if req.TripType == "instant" {
			instantFee := basePrice * 0.5
			totalAmount = basePrice + instantFee

			req.SeatsRequired = 1
		} else {
			totalAmount = basePrice * float64(req.SeatsRequired)
		}

		resp := EstimateTripPriceSwagger{
			DistanceKm:     fmt.Sprintf("%.2f", distance),
			VehicleType:    req.VehicleType,
			RatePerKm:      ratePerKm,
			BaseFare:       baseFare,
			Seats:          req.SeatsRequired,
			EstimatedPrice: fmt.Sprintf("%.2f", totalAmount),
			Message:        "Estimated price for your selected trip.",
		}

		return c.Status(fiber.StatusOK).JSON(resp)
	}
}

// @Summary      Find and Join a Trip
// @Description  Allows a passenger to search for an available trip that matches their pickup/dropoff and join it.
// @Tags         Trips, Reservations
// @Accept       json
// @Produce      json
// @Param        request body models.FindAndJoinTrip true "Trip Search and Join Request"
// @Success      200 {object} FindAndJoinTripResponse "Trip matched and reservation created"
// @Failure      400 {object} map[string]interface{} "Invalid input or validation failed"
// @Failure      404 {object} map[string]interface{} "No suitable trips found"
// @Failure      409 {object} map[string]interface{} "Trip not available or insufficient balance"
// @Router       /trips/book [post]
func FindAndJoinTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerID := c.Locals("user_id").(uint)

		var req models.FindAndJoinTrip
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		if req.SeatsRequired == 0 {
			req.SeatsRequired = 1
		}

		if err := validate.Struct(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed: " + err.Error()})
		}

		var pickupLoc, dropoffLoc models.Location
		if err := db.First(&pickupLoc, req.PickupLocationID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "pickup location not found"})
		}
		if err := db.First(&dropoffLoc, req.DropoffLocationID).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "dropoff location not found"})
		}

		query := db.Preload("Path.Locations").
			Preload("Driver").
			Where("status = ?", "available").
			Where("capacity >= ?", req.SeatsRequired)

		if req.VehicleType != "" {
			query = query.Where("car_type = ?", req.VehicleType)
		}

		if req.DesiredDeparture != nil {
			start := req.DesiredDeparture.Add(-30 * time.Minute)
			end := req.DesiredDeparture.Add(30 * time.Minute)
			query = query.Where("scheduled_start_time BETWEEN ? AND ?", start, end)
		} else {
			query = query.Where("scheduled_start_time > ?", time.Now())
		}

		var availableTrips []models.Trip
		if err := query.Find(&availableTrips).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error while searching for trips"})
		}

		var foundTrip models.Trip
		for _, trip := range availableTrips {
			var pickupIndex, dropoffIndex int = -1, -1
			for i, loc := range trip.Path.Locations {
				if loc.ID == req.PickupLocationID {
					pickupIndex = i
				}
				if loc.ID == req.DropoffLocationID {
					dropoffIndex = i
				}
			}
			if pickupIndex != -1 && dropoffIndex != -1 && dropoffIndex > pickupIndex {
				foundTrip = trip
				break
			}
		}

		if foundTrip.ID == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"message": "No suitable trips found."})
		}

		if foundTrip.DriverID == passengerID {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "you cannot join your own trip",
			})
		}

		var createdReservation models.Reservation
		err := db.Transaction(func(tx *gorm.DB) error {
			var tripToBook models.Trip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&tripToBook, foundTrip.ID).Error; err != nil {
				return errors.New("could not lock trip for booking")
			}

			if tripToBook.Status != "available" || tripToBook.Capacity < req.SeatsRequired {
				return errors.New("this trip is no longer available for the required seats")
			}

			var passenger models.User
			if err := tx.First(&passenger, passengerID).Error; err != nil {
				return errors.New("passenger not found")
			}
			totalAmount := tripToBook.Amount * float64(req.SeatsRequired)
			if float64(passenger.Balance) < totalAmount {
				return errors.New("insufficient balance")
			}
			passenger.Balance -= int64(totalAmount)
			if err := tx.Save(&passenger).Error; err != nil {
				return errors.New("failed to deduct balance")
			}

			reservation := models.Reservation{
				TripID:            tripToBook.ID,
				PassengerID:       passengerID,
				Status:            "pending_driver_confirmation",
				Amount:            totalAmount,
				EscrowStatus:      "pending",
				Seats:             req.SeatsRequired,
				PickupLocationID:  req.PickupLocationID,
				DropoffLocationID: req.DropoffLocationID,
			}

			if err := tx.Create(&reservation).Error; err != nil {
				return errors.New("failed to create reservation")
			}
			createdReservation = reservation

			payTxn := models.Transaction{
				UserID:    passenger.ID,
				Amount:    int64(totalAmount),
				Type:      "payment_to_escrow",
				Status:    "success",
				RelatedID: &reservation.ID,
			}

			if err := tx.Create(&payTxn).Error; err != nil {
				return errors.New("failed to create payment transaction")
			}

			if err := services.SendNotification(tx, tripToBook.DriverID,
				fmt.Sprintf("New reservation request from passenger %d for trip %d", passengerID,
					tripToBook.ID), "confirmation", &createdReservation.ID); err != nil {
				return errors.New("failed to send notification to driver")
			}

			tripToBook.Capacity -= req.SeatsRequired
			if tripToBook.Capacity <= 0 {
				tripToBook.Status = "booked"
			}
			return tx.Save(&tripToBook).Error
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}

		var fullReservation models.Reservation
		if err := db.Preload("PickupLocation").
			Preload("DropoffLocation").
			First(&fullReservation, createdReservation.ID).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load reservation details"})
		}

		resp := FindAndJoinTripResponse{
			Message: "Successfully found a trip! Waiting for driver confirmation.",
			Reservation: models.ReservationSwagger{
				ID:           fullReservation.ID,
				TripID:       fullReservation.TripID,
				PassengerID:  fullReservation.PassengerID,
				Status:       fullReservation.Status,
				Seats:        fullReservation.Seats,
				Amount:       fullReservation.Amount,
				EscrowStatus: fullReservation.EscrowStatus,
				PickupLocation: models.LocationSwagger{
					ID:   fullReservation.PickupLocation.ID,
					Name: fullReservation.PickupLocation.Name,
					Lat:  fullReservation.PickupLocation.Lat,
					Lng:  fullReservation.PickupLocation.Lng,
				},
				DropoffLocation: models.LocationSwagger{
					ID:   fullReservation.DropoffLocation.ID,
					Name: fullReservation.DropoffLocation.Name,
					Lat:  fullReservation.DropoffLocation.Lat,
					Lng:  fullReservation.DropoffLocation.Lng,
				},
			},
		}

		return c.Status(fiber.StatusOK).JSON(resp)
	}
}

// @Summary      Confirm or Reject a Reservation
// @Description  Allows the driver to confirm or reject a pending reservation. Only the assigned driver can perform this action.
// @Tags         Reservations
// @Accept       json
// @Produce      json
// @Param        id path int true "Reservation ID"
// @Param        request body DriverConfirmationRequest true "Driver Confirmation Request"
// @Success      200 {object} ConfirmationResponse "Reservation confirmation result"
// @Failure      400 {object} map[string]string "Invalid input or bad request"
// @Failure      404 {object} map[string]string "Reservation not found"
// @Failure      409 {object} map[string]string "Conflict or unauthorized action"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /trips/reservations/{id}/confirm [post]
func ConfirmReservation(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)

		reservationID, err := c.ParamsInt("id")
		if err != nil || reservationID <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
		}

		var req DriverConfirmationRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		var reservation models.Reservation
		err = db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Preload("Trip.Driver").First(&reservation, reservationID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("reservation not found")
				}
				return errors.New("database error while finding reservation")
			}

			if reservation.Trip.DriverID != driverUserID {
				return errors.New("unauthorized: only the trip driver can confirm/reject this reservation")
			}

			if reservation.Status != "pending_driver_confirmation" {
				return errors.New("this reservation is not in a pending confirmation state")
			}

			var tripToUpdate models.Trip
			if err := tx.First(&tripToUpdate, reservation.TripID).Error; err != nil {
				return errors.New("failed to find associated trip")
			}

			switch req.Action {
			case "confirm":
				reservation.Status = "confirmed"

			case "reject":
				reservation.Status = "rejected"
				reservation.EscrowStatus = "refunded"

				var passenger models.User
				if err := tx.First(&passenger, reservation.PassengerID).Error; err != nil {
					return errors.New("passenger not found for refund")
				}
				passenger.Balance += int64(reservation.Amount)
				if err := tx.Save(&passenger).Error; err != nil {
					return errors.New("failed to refund passenger")
				}

				refundTxn := models.Transaction{
					UserID:    passenger.ID,
					Amount:    int64(reservation.Amount),
					Type:      "refund_to_user",
					Status:    "success",
					RelatedID: &reservation.ID,
				}
				if err := tx.Create(&refundTxn).Error; err != nil {
					return errors.New("failed to create refund transaction")
				}

				tripToUpdate.Capacity += 1
				if tripToUpdate.Status == "booked" && tripToUpdate.Capacity > 0 {
					tripToUpdate.Status = "available"
				}

			default:
				return errors.New("invalid action specified")
			}

			if err := services.SendNotification(tx, reservation.PassengerID,
				fmt.Sprintf("Your reservation %d has been %s by the driver.", reservation.ID, reservation.Status),
				"inform", &reservation.ID); err != nil {
				return errors.New("failed to send notification to passenger")
			}

			if err := tx.Save(&reservation).Error; err != nil {
				return errors.New("failed to update reservation status")
			}

			if err := tx.Save(&tripToUpdate).Error; err != nil {
				return errors.New("failed to update trip after confirmation/rejection")
			}

			return nil
		})

		if err != nil {
			switch {
			case errors.Is(err, gorm.ErrRecordNotFound):
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case strings.Contains(err.Error(), "unauthorized"):
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			case strings.Contains(err.Error(), "pending confirmation state"):
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		resp := ConfirmationResponse{
			Message:       fmt.Sprintf("Reservation %s successfully.", req.Action),
			ReservationID: reservationID,
			Status:        reservation.Status,
			Action:        req.Action,
		}

		return c.Status(fiber.StatusOK).JSON(resp)
	}
}

// @Summary      Start a Trip
// @Description  Allows the driver to start a trip once it's ready to begin. Only the assigned driver can start the trip.
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        id path int true "Trip ID"
// @Success      200 {object} TripStatusResponse "Trip started successfully"
// @Failure      400 {object} map[string]string "Invalid trip ID"
// @Failure      401 {object} map[string]string "Unauthorized - not the trip's driver"
// @Failure      404 {object} map[string]string "Trip not found"
// @Failure      409 {object} map[string]string "Trip cannot be started in its current state"
// @Failure      500 {object} map[string]string "Internal server error"
// @Router       /trips/start/{id} [post]
func StartTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil || tripID <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		var updatedTrip models.Trip

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&trip, tripID).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("trip not found")
				}
				return errors.New("database error while finding trip")
			}

			if trip.DriverID != driverUserID {
				return errors.New("unauthorized: you are not the driver of this trip")
			}

			if trip.Status != "available" && trip.Status != "booked" {
				return errors.New("trip cannot be started in its current state")
			}

			trip.Status = "in_progress"
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to update trip status")
			}

			updatedTrip = trip
			return nil
		})

		if err != nil {
			switch err.Error() {
			case "unauthorized: you are not the driver of this trip":
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			case "trip not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "trip cannot be started in its current state":
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		resp := TripStatusResponse{
			Message: "Trip started successfully!",
			Trip: TripStatusDetail{
				ID:                 updatedTrip.ID,
				Status:             updatedTrip.Status,
				DriverID:           updatedTrip.DriverID,
				ScheduledStartTime: updatedTrip.ScheduledStartTime,
			},
		}

		return c.Status(fiber.StatusOK).JSON(resp)
	}
}

// PassengerConfirmArrival godoc
// @Summary      Confirm Passenger Arrival
// @Description  Passenger confirms arrival at dropoff. If this is the last active reservation,
//
//	the system will also mark missing passengers as no_show and complete the trip.
//
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        id   path int true "Trip ID"
// @Param        body body LocationConfirmationByIDRequest true "Current Location ID"
// @Success      200 {object} map[string]string "Arrival confirmed successfully"
// @Failure      400 {object} map[string]string "Invalid request or location"
// @Failure      404 {object} map[string]string "Reservation not found"
// @Failure      409 {object} map[string]string "Invalid state or too far from destination"
// @Router       /trips/confirm/{id}/passenger [post]
func PassengerConfirmArrival(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerUserID := c.Locals("user_id").(uint)

		tripID, err := c.ParamsInt("id")
		if err != nil || tripID <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		var req LocationConfirmationByIDRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input format"})
		}

		err = db.Transaction(func(tx *gorm.DB) error {
			var res models.Reservation
			if err := tx.
				Preload("Trip.Driver").
				Preload("DropoffLocation").
				Where("trip_id = ? AND passenger_id = ?", tripID, passengerUserID).
				First(&res).Error; err != nil {

				if errors.Is(err, gorm.ErrRecordNotFound) {
					return errors.New("reservation not found for this trip")
				}
				return errors.New("database error while finding reservation")
			}

			if res.Trip.Status != "in_progress" && res.Trip.Status != "on_route" {
				return errors.New("trip is not currently in progress")
			}

			if res.Status != "confirmed" && res.Status != "checked_in" {
				return errors.New("reservation is not active")
			}

			var currentLoc models.Location
			if err := tx.First(&currentLoc, req.CurrentLocationID).Error; err != nil {
				return errors.New("invalid current location ID")
			}

			dist := Haversine(
				currentLoc.Lat, currentLoc.Lng,
				res.DropoffLocation.Lat, res.DropoffLocation.Lng,
			)
			if dist > 0.5 {
				return errors.New("you are not close enough to the dropoff location")
			}

			now := time.Now()
			updateData := map[string]interface{}{
				"status":       "completed",
				"dropoff_time": now,
			}
			updateData["escrow_status"] = "released_to_driver"

			if err := tx.Model(&res).Updates(updateData).Error; err != nil {
				return errors.New("failed to update reservation")
			}

			driver := res.Trip.Driver
			driver.Balance += int64(res.Amount)
			if err := tx.Save(&driver).Error; err != nil {
				return errors.New("failed to credit driver")
			}

			txn := models.Transaction{
				UserID:    driver.ID,
				Amount:    int64(res.Amount),
				Type:      "release_to_driver",
				Status:    "success",
				RelatedID: &res.ID,
			}
			if err := tx.Create(&txn).Error; err != nil {
				return errors.New("failed to create release_to_driver transaction")
			}

			var allRes []models.Reservation
			if err := tx.
				Where("trip_id = ?", tripID).
				Find(&allRes).Error; err != nil {
				return errors.New("failed to fetch trip reservations")
			}

			markTime := time.Now()

			for _, r := range allRes {
				if r.Status == "completed" || r.Status == "cancelled" || r.Status == "no_show" {
					continue
				}

				if (r.Status == "confirmed" || r.Status == "") && r.BoardingTime == nil {
					upd := map[string]interface{}{
						"status":     "no_show",
						"no_show_at": markTime,
					}

					if err := tx.Model(&r).Updates(upd).Error; err != nil {
						return errors.New("failed to mark no_show for missing passenger")
					}

					if r.PassengerID != 0 {
						_ = tx.Model(&models.User{}).
							Where("id = ?", r.PassengerID).
							Update("no_show_count", gorm.Expr("no_show_count + 1")).Error
					}
				}

				if r.Status == "checked_in" && r.DropoffTime == nil {
					if err := tx.Model(&r).Updates(map[string]interface{}{
						"status":       "completed",
						"dropoff_time": markTime,
					}).Error; err != nil {
						return errors.New("failed to complete checked_in passenger")
					}
				}
			}

			var remaining int64
			if err := tx.Model(&models.Reservation{}).
				Where("trip_id = ? AND status NOT IN ?", tripID,
					[]string{"completed", "no_show", "cancelled"}).
				Count(&remaining).Error; err != nil {
				return errors.New("failed to count remaining reservations")
			}

			if remaining == 0 {
				if err := tx.Model(&models.Trip{}).
					Where("id = ?", tripID).
					Update("status", "completed").Error; err != nil {
					return errors.New("failed to complete trip")
				}
			}

			return nil
		})

		if err != nil {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "Arrival confirmed successfully!",
		})
	}
}

func GetMyPaths(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		var myPaths []models.Path
		if err := db.Preload("Locations").Where("driver_id = ?", userID).Find(&myPaths).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to retrieve your paths"})
		}

		return c.JSON(myPaths)
	}
}

// @Summary Cancel Reservation
// @Description Allows a passenger to cancel their reservation before trip starts. May include penalty if too close to departure time.
// @Tags Reservations
// @Produce json
// @Param id path int true "Reservation ID"
// @Success 200 {object} map[string]interface{} "Cancellation result with refund info"
// @Failure 400 {object} map[string]interface{} "Invalid reservation ID"
// @Failure 401 {object} map[string]interface{} "Unauthorized action"
// @Failure 404 {object} map[string]interface{} "Reservation not found"
// @Failure 409 {object} map[string]interface{} "Invalid reservation state or trip status"
// @Router /trips/cancel_reservation/{id} [post]
func CancelReservation(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		passengerUserID := c.Locals("user_id").(uint)
		reservationID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid reservation ID"})
		}

		var refundAmount, penaltyAmount float64

		err = db.Transaction(func(tx *gorm.DB) error {
			var reservation models.Reservation
			if err := tx.Preload("Trip.Driver").Preload("Passenger").
				First(&reservation, reservationID).Error; err != nil {
				return errors.New("reservation not found")
			}

			if reservation.PassengerID != passengerUserID {
				return errors.New("unauthorized: you can only cancel your own reservation")
			}
			if reservation.Status != "confirmed" && reservation.Status != "pending_driver_confirmation" {
				return errors.New("this reservation cannot be cancelled in its current state")
			}
			if reservation.Trip.Status == "in_progress" || reservation.Trip.Status == "completed" {
				return errors.New("cannot cancel a trip that is already in progress or completed")
			}

			tripToUpdate := &reservation.Trip
			tripToUpdate.Capacity += reservation.Seats
			if tripToUpdate.Status == "booked" {
				tripToUpdate.Status = "available"
			}

			cancellationDeadline := reservation.Trip.ScheduledStartTime.Add(-30 * time.Minute)
			now := time.Now().In(time.Local)

			if now.After(cancellationDeadline) {
				penaltyAmount = reservation.Amount * 0.5
				refundAmount = reservation.Amount - penaltyAmount

				reservation.Passenger.Balance += int64(refundAmount)
				reservation.Trip.Driver.Balance += int64(penaltyAmount)

				reservation.Status = "cancelled_with_penalty"
				reservation.EscrowStatus = "refunded_partially"

				refundTxn := models.Transaction{
					UserID:    reservation.PassengerID,
					Amount:    int64(refundAmount),
					Type:      "refund_to_user",
					Status:    "success",
					RelatedID: &reservation.ID,
				}
				if err := tx.Create(&refundTxn).Error; err != nil {
					return errors.New("failed to create refund transaction")
				}

				penaltyTxn := models.Transaction{
					UserID:    reservation.Trip.DriverID,
					Amount:    int64(penaltyAmount),
					Type:      "passenger_cancellation_compensation",
					Status:    "success",
					RelatedID: &reservation.ID,
				}
				if err := tx.Create(&penaltyTxn).Error; err != nil {
					return errors.New("failed to create penalty transaction")
				}

			} else {
				refundAmount = reservation.Amount
				reservation.Passenger.Balance += int64(reservation.Amount)
				reservation.Status = "cancelled"
				reservation.EscrowStatus = "refunded"

				refundTxn := models.Transaction{
					UserID:    reservation.PassengerID,
					Amount:    int64(refundAmount),
					Type:      "refund_to_user",
					Status:    "success",
					RelatedID: &reservation.ID,
				}
				if err := tx.Create(&refundTxn).Error; err != nil {
					return errors.New("failed to create refund transaction")
				}
			}

			for _, entity := range []interface{}{&reservation.Passenger, &reservation.Trip.Driver, tripToUpdate, &reservation} {
				if err := tx.Save(entity).Error; err != nil {
					return err
				}
			}

			return nil
		})

		if err != nil {
			switch err.Error() {
			case "unauthorized: you can only cancel your own reservation":
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			case "reservation not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "this reservation cannot be cancelled in its current state",
				"cannot cancel a trip that is already in progress or completed":
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message":        "Your reservation has been successfully cancelled.",
			"refund_amount":  fmt.Sprintf("%.2f", refundAmount),
			"penalty_amount": fmt.Sprintf("%.2f", penaltyAmount),
		})
	}
}

// @Summary      Cancel Trip
// @Description  Allows a driver to cancel their trip. Refunds all passengers and triggers emergency requests for confirmed bookings.
// @Tags         Trips
// @Produce      json
// @Param        id path int true "Trip ID"
// @Success      200 {object} CancelTripResponse "Trip cancelled successfully"
// @Failure      400 {object} map[string]interface{} "Invalid trip ID"
// @Failure      401 {object} map[string]interface{} "Unauthorized action"
// @Failure      404 {object} map[string]interface{} "Trip not found"
// @Failure      409 {object} map[string]interface{} "Trip cannot be cancelled in its current state"
// @Router       /trips/cancel/{id} [post]
func CancelTrip(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		driverUserID := c.Locals("user_id").(uint)
		tripID, err := c.ParamsInt("id")
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid trip ID"})
		}

		var penaltyApplied bool
		var refundedPassengers int

		err = db.Transaction(func(tx *gorm.DB) error {
			var trip models.Trip
			if err := tx.
				Preload("Driver").
				Preload("Reservations.Passenger").
				Preload("Reservations.PickupLocation").
				Preload("Reservations.DropoffLocation").
				First(&trip, tripID).Error; err != nil {
				return errors.New("trip not found")
			}

			if trip.DriverID != driverUserID {
				return errors.New("unauthorized: you can only cancel your own trip")
			}
			if trip.Status != "available" && trip.Status != "booked" {
				return errors.New("this trip cannot be cancelled in its current state")
			}

			const cancellationWindow = 30 * time.Minute
			const driverPenalty = 50.00
			now := time.Now().In(time.FixedZone("Asia/Bangkok", 7*3600))
			cancellationDeadline := trip.ScheduledStartTime.Add(-cancellationWindow)

			hasConfirmed := false
			for _, res := range trip.Reservations {
				if res.Status == "confirmed" {
					hasConfirmed = true
					break
				}
			}

			if now.After(cancellationDeadline) && hasConfirmed {
				trip.Driver.Balance -= driverPenalty
				if err := tx.Save(&trip.Driver).Error; err != nil {
					return errors.New("failed to apply driver penalty")
				}

				penaltyTxn := models.Transaction{
					UserID:    trip.Driver.ID,
					Amount:    int64(driverPenalty),
					Type:      "driver_penalty",
					Status:    "success",
					RelatedID: &trip.ID,
				}
				if err := tx.Create(&penaltyTxn).Error; err != nil {
					return errors.New("failed to create driver penalty transaction")
				}

				penaltyApplied = true
			}

			redisAddr := os.Getenv("REDIS_ADDR")
			if redisAddr == "" {
				redisAddr = "localhost:6379"
			}
			client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
			defer client.Close()

			for _, res := range trip.Reservations {
				if res.Status == "confirmed" {
					emergencyReq := models.EmergencyTripRequest{
						PassengerID:    res.PassengerID,
						OriginalTripID: trip.ID,
						OriginLat:      res.PickupLocation.Lat,
						OriginLng:      res.PickupLocation.Lng,
						DestLat:        res.DropoffLocation.Lat,
						DestLng:        res.DropoffLocation.Lng,
						Amount:         res.Amount,
						Seats:          res.Seats,
						Status:         "searching_active",
						ExpiryTime:     time.Now().Add(15 * time.Minute),
					}
					if err := tx.Create(&emergencyReq).Error; err != nil {
						return errors.New("failed to create emergency request")
					}
					payload, _ := json.Marshal(map[string]interface{}{"request_id": emergencyReq.ID})
					client.Enqueue(asynq.NewTask("emergency:process", payload))
				}

				res.Passenger.Balance += int64(res.Amount)
				res.Status = "cancelled_by_driver"
				res.EscrowStatus = "refunded"

				if err := tx.Save(&res.Passenger).Error; err != nil {
					return errors.New("failed to refund passenger")
				}
				if err := tx.Save(&res).Error; err != nil {
					return errors.New("failed to update reservation")
				}

				refundTxn := models.Transaction{
					UserID:    res.PassengerID,
					Amount:    int64(res.Amount),
					Type:      "refund_to_user",
					Status:    "success",
					RelatedID: &res.ID,
				}
				if err := tx.Create(&refundTxn).Error; err != nil {
					return errors.New("failed to create refund transaction")
				}
			}

			refundedPassengers = len(trip.Reservations)

			trip.Status = "cancelled"
			if err := tx.Save(&trip).Error; err != nil {
				return errors.New("failed to cancel trip")
			}

			return nil
		})

		if err != nil {
			switch err.Error() {
			case "unauthorized: you can only cancel your own trip":
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
			case "trip not found":
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
			case "this trip cannot be cancelled in its current state":
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			default:
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
			}
		}

		resp := CancelTripResponse{
			Message:            "Trip cancelled successfully. All passengers have been notified and refunded.",
			RefundedPassengers: refundedPassengers,
			PenaltyApplied:     penaltyApplied,
		}
		return c.Status(fiber.StatusOK).JSON(resp)
	}
}

func FindNearestLocationHandler(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		latStr := c.Query("lat")
		lngStr := c.Query("lng")
		if latStr == "" || lngStr == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Latitude and longitude are required"})
		}
		lat, errLat := strconv.ParseFloat(latStr, 64)
		lng, errLng := strconv.ParseFloat(lngStr, 64)
		if errLat != nil || errLng != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid latitude or longitude"})
		}
		nearestLocation, err := FindNearestLocation(db, lat, lng)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "No locations found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database query failed"})
		}

		return c.JSON(fiber.Map{
			"location":    nearestLocation,
			"distance_km": math.Round(nearestLocation.Distance*1000) / 1000,
		})
	}
}

func Haversine(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371.0 // รัศมีโลก (กม.)
	dLat := (lat2 - lat1) * math.Pi / 180.0
	dLon := (lon2 - lon1) * math.Pi / 180.0

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180.0)*math.Cos(lat2*math.Pi/180.0)*
			math.Sin(dLon/2)*math.Sin(dLon/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

// @Summary      Submit a review for a driver
// @Description  Allows a passenger to rate and comment on a driver after a trip
// @Tags         Trips
// @Accept       json
// @Produce      json
// @Param        id path int true "Trip ID"
// @Param        body body ReviewRequest true "Review Body"
// @Success      200 {object} dto.ReviewResponse "Review submitted successfully"
// @Failure      400 {object} ErrorResponse "Invalid request"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "Trip not found"
// @Failure      500 {object} ErrorResponse "Could not submit review"
// @Router       /trips/{id}/rating [post]
// @Security     BearerAuth
func ReviewDriver(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		tripIDParam := c.Params("id")
		tripIDUint, err := strconv.ParseUint(tripIDParam, 10, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid id"})
		}

		var body ReviewRequest
		if err := c.BodyParser(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
		}

		if body.Score == 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Rating is required"})
		}

		var trip models.Trip
		if err := db.Where("id = ?", uint(tripIDUint)).First(&trip).Error; err != nil {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Trip not found"})
		}

		review := models.Review{
			ReviewerUserID: userID,
			TripID:         &trip.ID,
			Detail:         body.Comment,
			Score:          body.Score,
		}

		if err := db.Create(&review).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not submit review", "detail": err.Error()})
		}

		response := dto.ReviewResponse{
			Score:   review.Score,
			Comment: review.Detail,
		}

		return c.JSON(fiber.Map{
			"message": "Review submitted successfully",
			"review":  response,
		})
	}
}

// @Summary      Confirm passenger boarding time
// @Description  When passenger confirms boarding, save the current time to Reservation.BoardingTime
// @Tags         Trips
// @Produce      json
// @Param        id path int true "Reservation ID"
// @Success      200 {object} map[string]interface{} "Boarding time recorded successfully"
// @Failure      400 {object} ErrorResponse "Invalid request"
// @Failure      401 {object} ErrorResponse "Unauthorized"
// @Failure      404 {object} ErrorResponse "Reservation not found"
// @Failure      500 {object} ErrorResponse "Failed to update boarding time"
// @Router       /reservation/{id}/boarding [post]
// @Security     BearerAuth
func Boarding(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		userID := c.Locals("user_id").(uint)

		// รับ reservation_id จาก path parameter
		reservationID := c.Params("id")
		if reservationID == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Reservation ID is required"})
		}

		var reservation models.Reservation
		if err := db.Where("id = ? AND passenger_id = ?", reservationID, userID).First(&reservation).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Reservation not found"})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database error"})
		}

		now := time.Now()
		reservation.BoardingTime = &now

		if err := db.Save(&reservation).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update boarding time"})
		}

		return c.JSON(fiber.Map{
			"message":       "Boarding time recorded successfully",
			"reservationID": reservation.ID,
			"boarding_time": reservation.BoardingTime,
		})
	}
}
