// main.go - Entry point utama server BioSync
// Menginisialisasi Fiber HTTP server, koneksi database, MQTT subscriber, dan Cron scheduler

package main

import (
	"biosync/backend/config"
	"biosync/backend/internal/handler"
	"biosync/backend/internal/middleware"
	"biosync/backend/internal/model"
	mqttSub "biosync/backend/internal/mqtt"
	"biosync/backend/internal/repository"
	"biosync/backend/internal/scheduler"
	"biosync/backend/internal/service"
	"biosync/backend/pkg/llm"
	"biosync/backend/pkg/response"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	// Muat konfigurasi dari .env
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[MAIN] Gagal memuat konfigurasi: %v", err)
	}

	// Inisialisasi koneksi PostgreSQL
	db, err := initDatabase(cfg)
	if err != nil {
		log.Fatalf("[MAIN] Gagal koneksi ke database: %v", err)
	}

	// Jalankan auto-migrate untuk semua model
	if err := autoMigrate(db); err != nil {
		log.Fatalf("[MAIN] Gagal menjalankan migrasi database: %v", err)
	}
	log.Println("[MAIN] Migrasi database berhasil")

	// Inisialisasi semua repository
	userRepo := repository.NewUserRepository(db)
	deviceRepo := repository.NewDeviceRepository(db)
	sensorRepo := repository.NewSensorReadingRepository(db)
	predictionRepo := repository.NewPredictionRepository(db)
	alertRepo := repository.NewAlertRepository(db)

	// Inisialisasi client Python Engine
	llmClient := llm.NewClient(cfg.PythonEngineURL, cfg.PythonEngineTimeout)

	// Inisialisasi semua service
	ingestionSvc := service.NewIngestionService(deviceRepo, sensorRepo, alertRepo)
	predictionSvc := service.NewPredictionService(deviceRepo, sensorRepo, predictionRepo, llmClient)

	// Inisialisasi semua handler
	authHandler := handler.NewAuthHandler(userRepo, cfg.JWTSecret, cfg.JWTExpiredHours)
	userHandler := handler.NewUserHandler(userRepo)
	deviceHandler := handler.NewDeviceHandler(deviceRepo)
	sensorHandler := handler.NewSensorHandler(sensorRepo, deviceRepo)
	predictionHandler := handler.NewPredictionHandler(predictionRepo, deviceRepo, predictionSvc, cfg.AppEnv)
	alertHandler := handler.NewAlertHandler(alertRepo, deviceRepo)

	// Inisialisasi Fiber dengan konfigurasi yang tepat
	app := fiber.New(fiber.Config{
		AppName:      "BioSync Backend v1.0",
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		// Handler error global agar semua panic tertangkap
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			// Fiber HTTPError (misal dari c.SendStatus) sudah punya status code
			if e, ok := err.(*fiber.Error); ok {
				return response.Error(c, e.Code, e.Message)
			}
			log.Printf("[ERROR] Internal server error: %v", err)
			return response.Error(c, fiber.StatusInternalServerError, "Terjadi kesalahan internal server")
		},
	})

	// Daftarkan middleware global
	app.Use(recover.New())         // Tangkap panic agar server tidak crash
	app.Use(logger.New())          // Log setiap HTTP request
	app.Use(middleware.CORSMiddleware())     // Izinkan akses dari frontend
	app.Use(middleware.RateLimitMiddleware()) // Batasi jumlah request per IP

	// Daftarkan semua route API
	setupRoutes(app, cfg, authHandler, userHandler, deviceHandler, sensorHandler, predictionHandler, alertHandler, db, llmClient)

	// Mulai MQTT subscriber
	mqttSubscriber, err := mqttSub.NewSubscriber(mqttSub.Config{
		Broker:   cfg.MQTTBroker,
		ClientID: cfg.MQTTClientID,
		Username: cfg.MQTTUsername,
		Password: cfg.MQTTPassword,
	}, ingestionSvc, deviceRepo)

	if err != nil {
		log.Printf("[MAIN] Peringatan: Gagal koneksi ke MQTT broker: %v", err)
	} else {
		log.Println("[MAIN] MQTT subscriber berhasil dimulai")
	}

	// Mulai cron scheduler untuk batch prediction
	cronScheduler := scheduler.NewCronScheduler(predictionSvc, cfg.CronDevMode)
	if err := cronScheduler.Start(); err != nil {
		log.Printf("[MAIN] Peringatan: Gagal memulai cron scheduler: %v", err)
	}

	// Jalankan server di goroutine terpisah agar bisa graceful shutdown
	go func() {
		addr := fmt.Sprintf(":%s", cfg.AppPort)
		log.Printf("[MAIN] Server BioSync berjalan di http://localhost%s", addr)
		if err := app.Listen(addr); err != nil {
			log.Fatalf("[MAIN] Server berhenti dengan error: %v", err)
		}
	}()

	// Tunggu sinyal shutdown (Ctrl+C atau SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[MAIN] Menerima sinyal shutdown, menghentikan server...")

	// Graceful shutdown
	if err := app.Shutdown(); err != nil {
		log.Printf("[MAIN] Error saat shutdown server: %v", err)
	}

	// Hentikan komponen lain
	cronScheduler.Stop()
	if mqttSubscriber != nil {
		mqttSubscriber.Disconnect()
	}

	log.Println("[MAIN] Server BioSync berhasil dihentikan")
}

// initDatabase - Menginisialisasi koneksi ke PostgreSQL menggunakan GORM
// Parameter cfg: Konfigurasi aplikasi yang berisi detail koneksi database
// Return: instance GORM DB dan error jika gagal
func initDatabase(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Info),
		// Semua timestamp wajib UTC
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})

	if err != nil {
		return nil, fmt.Errorf("gagal membuka koneksi database: %w", err)
	}

	// Konfigurasi connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gagal mendapatkan SQL DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// autoMigrate - Menjalankan auto-migrate GORM untuk semua model
// Parameter db: Instance GORM DB
// Return: error jika gagal
func autoMigrate(db *gorm.DB) error {
	// Aktifkan ekstensi uuid-ossp agar fungsi uuid_generate_v4() tersedia di PostgreSQL
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		return fmt.Errorf("gagal mengaktifkan ekstensi uuid-ossp: %w", err)
	}

	return db.AutoMigrate(
		&model.User{},
		&model.Device{},
		&model.APIKey{},
		&model.SensorReading{},
		&model.PredictionJob{},
		&model.Prediction{},
		&model.PredictionSummary{},
		&model.Alert{},
	)
}

// setupRoutes - Mendaftarkan semua route API ke Fiber app
// Parameter app: Instance Fiber
// Parameter cfg: Konfigurasi aplikasi
// Parameter semua handler yang sudah diinisialisasi
func setupRoutes(
	app *fiber.App,
	cfg *config.Config,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	deviceHandler *handler.DeviceHandler,
	sensorHandler *handler.SensorHandler,
	predictionHandler *handler.PredictionHandler,
	alertHandler *handler.AlertHandler,
	db *gorm.DB,
	llmClient *llm.Client,
) {
	// Middleware autentikasi JWT
	authMiddleware := middleware.AuthMiddleware(cfg.JWTSecret)
	// Middleware opsional — membaca token jika ada, tapi tidak menolak jika tidak ada
	optionalAuth := middleware.OptionalAuthMiddleware(cfg.JWTSecret)

	// Kelompok route API v1
	api := app.Group("/api/v1")

	// Health check — endpoint publik tanpa autentikasi
	api.Get("/health", func(c *fiber.Ctx) error {
		// Cek status database
		dbStatus := "ok"
		sqlDB, err := db.DB()
		if err != nil || sqlDB.Ping() != nil {
			dbStatus = "down"
		}

		// Cek status Python Engine
		pythonStatus := "ok"
		if !llmClient.HealthCheck() {
			pythonStatus = "down"
		}

		// Tentukan pesan berdasarkan status komponen
		allOk := dbStatus == "ok" && pythonStatus == "ok"
		message := "OK"
		if !allOk {
			message = "Sebagian layanan tidak tersedia"
		}

		return response.Success(c, fiber.StatusOK, fiber.Map{
			"server":        "ok",
			"database":      dbStatus,
			"python_engine": pythonStatus,
			"mqtt":          "ok", // MQTT tidak blocking saat startup
		}, message)
	})

	// Route autentikasi
	auth := api.Group("/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", authMiddleware, authHandler.Logout)

	// Route user (hanya admin)
	users := api.Group("/users", authMiddleware, middleware.AdminOnly())
	users.Get("/", userHandler.GetAll)
	users.Post("/", userHandler.Create)
	users.Put("/:id", userHandler.Update)
	users.Delete("/:id", userHandler.Delete)

	// Route device — read publik (optionalAuth), write hanya admin (authMiddleware)
	api.Get("/devices", optionalAuth, deviceHandler.GetAll)
	api.Get("/devices/:id", optionalAuth, deviceHandler.GetByID)
	api.Post("/devices", authMiddleware, middleware.AdminOnly(), deviceHandler.Create)
	api.Put("/devices/:id", authMiddleware, middleware.AdminOnly(), deviceHandler.Update)
	api.Delete("/devices/:id", authMiddleware, middleware.AdminOnly(), deviceHandler.Delete)

	// Route sensor readings — publik (optionalAuth)
	api.Get("/devices/:id/readings", optionalAuth, sensorHandler.GetReadings)
	api.Get("/devices/:id/readings/latest", optionalAuth, sensorHandler.GetLatest)

	// Route predictions — publik (optionalAuth)
	api.Get("/devices/:id/predictions", optionalAuth, predictionHandler.GetByDevice)
	api.Get("/devices/:id/predictions/latest", optionalAuth, predictionHandler.GetLatestByDevice)

	// Route alerts — publik (optionalAuth)
	api.Get("/devices/:id/alerts", optionalAuth, alertHandler.GetByDevice)

	// Route predictions jobs (admin only)
	predictions := api.Group("/predictions", authMiddleware)
	predictions.Get("/jobs", middleware.AdminOnly(), predictionHandler.GetJobs)

	// Route alerts global (admin only)
	alerts := api.Group("/alerts", authMiddleware, middleware.AdminOnly())
	alerts.Get("/", alertHandler.GetAll)
	alerts.Patch("/:id/resolve", alertHandler.Resolve)

	// Route admin tools
	admin := api.Group("/admin", authMiddleware, middleware.AdminOnly())
	admin.Post("/predictions/trigger", predictionHandler.TriggerBatchPrediction)
	admin.Delete("/predictions/clear-fallback", predictionHandler.ClearFallbackSummaries)
}
