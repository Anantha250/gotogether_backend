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
	"Softdev_Backend/services"
)

func Route(db *gorm.DB, cld *cloudinary.Cloudinary, rdc *redis.Client) *fiber.App {
	app := fiber.New()

	// Serve ไฟล์ในโฟลเดอร์ uploads
	app.Static("/uploads", "./uploads")

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:5173,http://129.150.62.182:8888,http://localhost:3000",
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Authorization, Content-Type",
		AllowCredentials: true,
	}))

	app.Get("/", Controller.Index)

	app.Get("/info", Controller.Info)

	app.Post("/User/register", Controller.Register(db, cld))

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

	app.Post("/topup/cancel", Middleware.JWT_Handler(), Controller.CancelTopUp(db))

	// app.Post("/pay", Middleware.JWT_Handler(), Controller.Pay(db))

	app.Post("/withdraw", Middleware.JWT_Handler(), Controller.Withdraw(db))

	app.Get("/transactions/history", Middleware.JWT_Handler(), Controller.GetTransactionHistory(db))

	app.Get("/reservations/history", Middleware.JWT_Handler(), Controller.GetMyReservations(db))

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

	app.Post("/driver/linkbank", Middleware.JWT_Handler(), Controller.LinkBankAccount(db))

	app.Delete("/driver/vehicles/:id", Middleware.JWT_Handler(), Controller.DeleteVehicle(db))

	app.Get("/locations", Controller.GetAllLocations(db))

	app.Get("/locations/list", Controller.GetLocationsByIDs(db))

	app.Get("/driver/vehicles", Middleware.JWT_Handler(), Controller.GetMyVehicles(db))

	trip := app.Group("/trips", Middleware.JWT_Handler())
	{
		trip.Post("/create", Controller.CreateTrip(db))
		trip.Get("/view", Controller.GetALLTrips(db))
		trip.Get("/view/status", Controller.GetTripsByStatus(db))
		trip.Get("/view/:id", Controller.GetTripByID(db))
		trip.Post("/estimate", Controller.EstimateTripPrice(db))
		trip.Post("/book", Controller.FindAndJoinTrip(db))
		trip.Post("/reservations/:id/confirm", Controller.ConfirmReservation(db))
		trip.Post("/confirm/:id/passenger", Controller.PassengerConfirmArrival(db))
		trip.Post("/start/:id", Controller.StartTrip(db))
		trip.Post("/cancel/:id", Controller.CancelTrip(db))
		trip.Post("/cancel_reservation/:id", Controller.CancelReservation(db))
		// trip.Post("/cancel/:id", Controller.CancelTrip(db))
		trip.Post("/:id/rating", Controller.ReviewDriver(db))
	}

	packageGroup := app.Group("/daily-packages", Middleware.JWT_Handler())

	// Driver
	packageGroup.Post("/offers", Controller.CreateDriverOffer(db))
	packageGroup.Get("/offers/me", Controller.GetMyDriverOffers(db))
	packageGroup.Post("/offers/:id/cancel", Controller.CancelDriverOffer(db))

	// Passenger
	packageGroup.Post("/requests", Controller.CreatePassengerRequest(db))
	packageGroup.Get("/requests/me", Controller.GetMyPassengerRequests(db))
	packageGroup.Post("/requests/:id/cancel", Controller.CancelPassengerRequest(db))

	locationGroup := app.Group("/locations")
	locationGroup.Get("/find-nearest", Controller.FindNearestLocationHandler(db))

	instantTripGroup := app.Group("/instant-trips", Middleware.JWT_Handler())
	instantTripGroup.Post("/", Controller.CreateInstantTrip(db))
	instantTripGroup.Get("/board", Controller.GetInstantTripBoard(db))
	instantTripGroup.Post("/:id/accept", Controller.AcceptInstantTrip(db))

	app.Patch("/user/profile/edit", Middleware.JWT_Handler(), Controller.UpdateProfile(db))

	app.Post("/user/profile/edit-picture", Middleware.JWT_Handler(), Controller.UploadProfilePictureCloudinary(db, cld))

	app.Get("/user/history", Middleware.JWT_Handler(), Controller.GetPassengerTripHistory(db))

	app.Get("/driver/history", Middleware.JWT_Handler(), Controller.GetDriverTripHistory(db))

	app.Post("/driver/addVehicle", Middleware.JWT_Handler(), Controller.AddVehicle(db))

	app.Post("/report", Middleware.JWT_Handler(), Controller.Report(db))

	app.Post("/reservation/:id/boarding", Middleware.JWT_Handler(), Controller.Boarding(db))

	app.Get("/driver/bank-account", Middleware.JWT_Handler(), Controller.GetBankAccount(db))

	emergencyGroup := app.Group("/emergency-requests", Middleware.JWT_Handler())
	emergencyGroup.Post("/:id/accept-active/:trip_id", Controller.AcceptActiveEmergencyRequest(db))
	emergencyGroup.Post("/:id/accept-historical", Controller.AcceptHistoricalEmergencyRequest(db))

	wsc := Controller.NewWebSocketController(db, rdc)
	app.Get("/ws/driver", websocket.New(wsc.DriverSocket))
	app.Get("/ws/passenger", websocket.New(wsc.PassengerSocket))

	// Notification
	noti := app.Group("/notifications", Middleware.JWT_Handler())
	{
		noti.Get("/my", Controller.GetNotifications(db))        //Get user's notifications
		noti.Post("/create", Controller.CreateNotification(db)) //Create notification for user (for testing purposes)
	}

	// ใช้ test
	// ####################################################################
	app.Post("/test/add-driver-package", Controller.AddDriverPackage(db))
	app.Get("/test/driver-package", Controller.GetDriverPackage(db))
	app.Post("/test/add-passenger-package", Controller.AddPassengerPackage(db))
	app.Post("/test/create-path", Controller.CreatePath(db))
	app.Post("/test/add-driver-acc", Controller.AddDriverAccount(db))
	app.Get("/test/path", Controller.GetPath(db))

	app.Get("/test/test_endpoint", Controller.TestEndpoint(db))
	app.Get("/test/daily_match", func(c *fiber.Ctx) error {
		services.MatchOfferWithRequest(db)
		return c.SendString("Daily match executed")
	})
	app.Get("/test/reset_package", func(c *fiber.Ctx) error {
		services.ResetPackageStatus(db)
		return c.SendString("Package status reset executed")
	})
	app.Get("/test/clean_old_packages", func(c *fiber.Ctx) error {
		services.CleanOldPackages(db)
		return c.SendString("Clean old packages executed")
	})
	// ####################################################################

	app.Post("/driver/add-vehicle", Middleware.JWT_Handler(), Controller.AddVehicle(db))
	return app
}
