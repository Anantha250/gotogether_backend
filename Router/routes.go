package router

import (
	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	Controller "Softdev_Backend/controllers"
	Middleware "Softdev_Backend/middleware"
)

func Route(db *gorm.DB, cld *cloudinary.Cloudinary, rdc *redis.Client) *fiber.App {
	app := fiber.New()

	// Serve ไฟล์ในโฟลเดอร์ uploads
	app.Static("/uploads", "./uploads")

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173",
		AllowMethods:     "GET,POST,PUT,DELETE",
		AllowHeaders:     "Authorization, Content-Type",
		AllowCredentials: true,
		// ExposeHeaders: "Content-Length",
		// MaxAge:       300,
	}))

	app.Get("/", Controller.Index)

	app.Get("/info", Controller.Info)

	app.Post("/User/register", func(c *fiber.Ctx) error {
		return Controller.Register(c, db)
	})

	app.Post("/User/login", func(c *fiber.Ctx) error {
		return Controller.Login(c, db)
	})

	app.Get("/User/profile", Middleware.JWT_Handler(), func(c *fiber.Ctx) error {
		return Controller.Profile(c, db)
	})

	app.Post("/User/logout", Controller.Logout)

	app.Get("/auth/google/login", Controller.GoogleLogin)

	app.Get("/auth/google/callback", Controller.GoogleCallback(db))

	app.Post("/topup", Middleware.JWT_Handler(), Controller.CreateTopUp(db))

	app.Post("/topup/confirm", Middleware.JWT_Handler(), Controller.ConfirmTopUp(db))

	// app.Post("/pay", Middleware.JWT_Handler(), Controller.Pay(db))

	app.Post("/withdraw", Middleware.JWT_Handler(), Controller.Withdraw(db))

	// app.Post("/pay/escrow", Middleware.JWT_Handler(), Controller.PayToEscrow(db))

	// app.Post("/pay/release", Middleware.JWT_Handler(), Controller.ReleaseToDriver(db))

	// app.Post("/trip/:id/complete", Middleware.JWT_Handler(), Controller.CompleteTrip(db))

	app.Get("/admin/allreports", Middleware.JWT_Handler(), Controller.GetAllReports(db))

	app.Get("/admin/pending-rep", Middleware.JWT_Handler(), Controller.GetPendingReports(db))

	app.Get("/admin/resolved-rep", Middleware.JWT_Handler(), Controller.GetResolvedReport(db))

	app.Put("/admin/reports/:id/resolve", Middleware.JWT_Handler(), Controller.ResolveReport(db))

	app.Put("/admin/users/:id/ban", Middleware.JWT_Handler(), Controller.BanUser(db))

	app.Put("/admin/users/:id/unban", Middleware.JWT_Handler(), Controller.UnbanUser(db))

	app.Post("/apply-driver", Middleware.JWT_Handler(), Controller.ApplyDriver(db))

	app.Get("/locations", Controller.GetAllLocations(db))

	app.Get("/driver/vehicles", Middleware.JWT_Handler(), Controller.GetVehiclesByDriverID(db))

	trip := app.Group("/trips", Middleware.JWT_Handler())
	{
		trip.Post("/create", Controller.CreateTrip(db))
		trip.Get("/view", Controller.GetALLTrips(db))
		trip.Get("view/:id", Controller.GetTripByID(db))
		trip.Post("/:id/book", Controller.FindAndJoinTrip(db))
		trip.Post("/reservations/:id/confirm", Controller.ConfirmReservation(db))
		trip.Post("/confirm/:id/passenger", Controller.PassengerConfirmArrival(db))
		trip.Post("/start/:id", Controller.StartTrip(db))
		trip.Post("/cancel/:id", Controller.CancelTrip(db))
		trip.Post("cancel_reservation/:id", Controller.CancelReservation(db))
		// trip.Post("/cancel/:id", Controller.CancelTrip(db))
		trip.Post("/:id/rating", Controller.ReviewDriver(db))
	}

	emergencyGroup := app.Group("/emergency-requests", Middleware.JWT_Handler())
	emergencyGroup.Post("/:id/accept-active/:trip_id", Controller.AcceptActiveEmergencyRequest(db))
	emergencyGroup.Post("/:id/accept-historical", Controller.AcceptHistoricalEmergencyRequest(db))

	driverPackageGroup := app.Group("/daily-packages", Middleware.JWT_Handler())
	driverPackageGroup.Post("/", Controller.CreateDailyPackage(db))

	passengerPackageGroup := app.Group("/daily-packages", Middleware.JWT_Handler())
	passengerPackageGroup.Post("/search-and-book", Controller.SearchAndBookPackage(db))

	// Daily Package Routes
	app.Get("/daily-packages", Controller.GetAllOpenPackages(db))
	app.Get("/daily-packages/:id", Controller.GetDailyPackageByID(db))

	packageGroup := app.Group("/daily-packages", Middleware.JWT_Handler())

	// Passenger
	packageGroup.Post("/search-and-book", Controller.SearchAndBookPackage(db))
	packageGroup.Get("/my-bookings", Controller.GetMyPackageReservations(db))
	packageGroup.Post("/reservations/:id/cancel", Controller.CancelPackageReservation(db))

	// Driver
	packageGroup.Post("/", Controller.CreateDailyPackage(db))
	packageGroup.Get("/me", Controller.GetMyCreatedPackages(db))

	locationGroup := app.Group("/locations")
	locationGroup.Get("/find-nearest", Controller.FindNearestLocationHandler(db))

	instantTripGroup := app.Group("/instant-trips", Middleware.JWT_Handler())
	instantTripGroup.Post("/", Controller.CreateInstantTrip(db))
	instantTripGroup.Get("/board", Controller.GetInstantTripBoard(db))
	instantTripGroup.Post("/:id/accept", Controller.AcceptInstantTrip(db))
		
	app.Patch("/user/profile/edit", Middleware.JWT_Handler(), Controller.UpdateProfile(db))

	app.Post("/user/profile/edit-picture", Middleware.JWT_Handler(), Controller.UploadProfilePictureCloudinary(db, cld))

	app.Post("/reservation/:id/location", Middleware.JWT_Handler(), Controller.UpdatePassengerLocation(db))

	app.Get("/user/history", Middleware.JWT_Handler(), Controller.GetPassengerTripHistory(db))

	app.Get("/driver/history", Middleware.JWT_Handler(), Controller.GetDriverTripHistory(db))

	app.Post("/report", Middleware.JWT_Handler(), Controller.Report(db))
	emergencyGroup := app.Group("/emergency-requests", Middleware.JWT_Handler())
	emergencyGroup.Post("/:id/accept-active/:trip_id", Controller.AcceptActiveEmergencyRequest(db))
	emergencyGroup.Post("/:id/accept-historical", Controller.AcceptHistoricalEmergencyRequest(db))

	wsc := Controller.NewWebSocketController(db, rdc)
	app.Get("/ws/driver", websocket.New(wsc.DriverSocket))
	app.Get("/ws/passenger", websocket.New(wsc.PassengerSocket))
	return app
}
