package Controller

import (
	"Softdev_Backend/dto"
	"Softdev_Backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// GetAllReports ดึงรายงานทั้งหมดสำหรับ admin
func GetAllReports(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		user := &models.User{}
		if err := db.First(user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		var reports []models.Report
		if err := db.
			Preload("Trip.Driver").
			Preload("Trip.Passenger").
			Preload("Trip.Reservations").
			Preload("ReportedUser").
			Find(&reports).Error; err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		var response []dto.ReportResponse
		for _, r := range reports {
			reportResp := dto.ReportResponse{
				ID: r.ID,
				ReportedUser: dto.UserResponse{
					ID:    r.ReportedUser.ID,
					Name:  r.ReportedUser.Name,
					Email: r.ReportedUser.Email,
				},
				Detail: r.Detail,
				Status: r.Status,
				Score:  r.Score,
			}

			if r.TripID != nil && r.Trip.ID != 0 {
				tripResp := dto.TripResponse{
					ID:      r.Trip.ID,
					Amount:  r.Trip.Amount,
					CarType: r.Trip.CarType,
					Status:  r.Trip.Status,
					Driver: dto.UserResponse{
						ID:    r.Trip.Driver.ID,
						Name:  r.Trip.Driver.Name,
						Email: r.Trip.Driver.Email,
					},
				}

				if r.Trip.PassengerID != nil && r.Trip.Passenger.ID != 0 {
					tripResp.Passenger = &dto.UserResponse{
						ID:    r.Trip.Passenger.ID,
						Name:  r.Trip.Passenger.Name,
						Email: r.Trip.Passenger.Email,
					}
				}

				for _, res := range r.Trip.Reservations {
					tripResp.Reservations = append(tripResp.Reservations, dto.ReservationResponse{
						ID:          res.ID,
						PassengerID: res.PassengerID,
						Seats:       res.Seats,
						Status:      res.Status,
						Amount:      res.Amount,
					})
				}

				reportResp.Trip = &tripResp
			}

			response = append(response, reportResp)
		}

		return c.JSON(response)
	}
}

func GetPendingReports(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// ตรวจสอบ user_id
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		// ตรวจสอบว่าเป็น admin
		user := &models.User{}
		if err := db.First(user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		// if user.Role != "admin" {
		// 	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		// }

		// query reports pending + preload relations
		var reports []models.Report
		if err := db.
			Where("status = ?", "pending").
			Preload("ReportedUser").
			Preload("Trip.Driver").
			Preload("Trip.Passenger").
			Preload("Trip.Reservations").
			Find(&reports).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		// map model -> DTO
		var response []dto.ReportResponse
		for _, r := range reports {
			reportResp := dto.ReportResponse{
				ID: r.ID,
				ReportedUser: dto.UserResponse{
					ID:    r.ReportedUser.ID,
					Name:  r.ReportedUser.Name,
					Email: r.ReportedUser.Email,
				},
				Detail: r.Detail,
				Status: r.Status,
				Score:  r.Score,
			}

			if r.TripID != nil && r.Trip.ID != 0 {
				tripResp := dto.TripResponse{
					ID:      r.Trip.ID,
					Amount:  r.Trip.Amount,
					CarType: r.Trip.CarType,
					Status:  r.Trip.Status,
					Driver: dto.UserResponse{
						ID:    r.Trip.Driver.ID,
						Name:  r.Trip.Driver.Name,
						Email: r.Trip.Driver.Email,
					},
				}

				if r.Trip.PassengerID != nil && r.Trip.Passenger.ID != 0 {
					tripResp.Passenger = &dto.UserResponse{
						ID:    r.Trip.Passenger.ID,
						Name:  r.Trip.Passenger.Name,
						Email: r.Trip.Passenger.Email,
					}
				}

				for _, res := range r.Trip.Reservations {
					tripResp.Reservations = append(tripResp.Reservations, dto.ReservationResponse{
						ID:          res.ID,
						PassengerID: res.PassengerID,
						Seats:       res.Seats,
						Status:      res.Status,
						Amount:      res.Amount,
					})
				}

				reportResp.Trip = &tripResp
			}

			response = append(response, reportResp)
		}

		return c.JSON(response)
	}
}

func GetResolvedReport(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		user := &models.User{}
		if err := db.First(user, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}
		if user.Role != "admin" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		var reports []models.Report
		if err := db.
			Where("status = ?", "resolved").
			Preload("ReportedUser").
			Preload("Trip.Driver").
			Preload("Trip.Passenger").
			Preload("Trip.Reservations").
			Find(&reports).Error; err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
		}

		var response []dto.ReportResponse
		for _, r := range reports {
			reportResp := dto.ReportResponse{
				ID: r.ID,
				ReportedUser: dto.UserResponse{
					ID:    r.ReportedUser.ID,
					Name:  r.ReportedUser.Name,
					Email: r.ReportedUser.Email,
				},
				Detail: r.Detail,
				Status: r.Status,
				Score:  r.Score,
			}

			if r.TripID != nil && r.Trip.ID != 0 {
				tripResp := dto.TripResponse{
					ID:      r.Trip.ID,
					Amount:  r.Trip.Amount,
					CarType: r.Trip.CarType,
					Status:  r.Trip.Status,
					Driver: dto.UserResponse{
						ID:    r.Trip.Driver.ID,
						Name:  r.Trip.Driver.Name,
						Email: r.Trip.Driver.Email,
					},
				}

				if r.Trip.PassengerID != nil && r.Trip.Passenger.ID != 0 {
					tripResp.Passenger = &dto.UserResponse{
						ID:    r.Trip.Passenger.ID,
						Name:  r.Trip.Passenger.Name,
						Email: r.Trip.Passenger.Email,
					}
				}

				for _, res := range r.Trip.Reservations {
					tripResp.Reservations = append(tripResp.Reservations, dto.ReservationResponse{
						ID:          res.ID,
						PassengerID: res.PassengerID,
						Seats:       res.Seats,
						Status:      res.Status,
						Amount:      res.Amount,
					})
				}

				reportResp.Trip = &tripResp
			}

			response = append(response, reportResp)
		}

		return c.JSON(response)
	}
}

// ResolveReport เปลี่ยนสถานะ report เป็น resolved
func ResolveReport(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		adminUser := &models.User{}
		if err := db.First(adminUser, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if adminUser.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		reportID := c.Params("id")
		report := &models.Report{}
		if err := db.First(report, reportID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "Report not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		report.Status = "resolved"
		db.Save(report)
		return c.JSON(report)
	}
}

// BanUser แบนผู้ใช้งาน
func BanUser(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		adminUser := &models.User{}
		if err := db.First(adminUser, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if adminUser.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		targetID := c.Params("id")
		user := &models.User{}
		if err := db.First(user, targetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		user.IsBanned = true
		db.Save(user)
		return c.JSON(fiber.Map{"message": "User banned"})
	}
}

// UnbanUser ปลดแบนผู้ใช้งาน
func UnbanUser(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		var userID uint
		switch id := c.Locals("user_id").(type) {
		case float64:
			userID = uint(id)
		case int:
			userID = uint(id)
		case uint:
			userID = id
		default:
			return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
		}

		adminUser := &models.User{}
		if err := db.First(adminUser, userID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		if adminUser.Role != "admin" {
			return c.Status(403).JSON(fiber.Map{"error": "Forbidden: Admin only"})
		}

		targetID := c.Params("id")
		user := &models.User{}
		if err := db.First(user, targetID).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.Status(404).JSON(fiber.Map{"error": "User not found"})
			}
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		user.IsBanned = false
		db.Save(user)
		return c.JSON(fiber.Map{"message": "User unbanned"})
	}
}
