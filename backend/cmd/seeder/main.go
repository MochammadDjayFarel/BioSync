// main.go - Seeder untuk mengisi data awal database BioSync
// Dijalankan sekali untuk membuat akun admin dan data dummy device

package main

import (
	"biosync/backend/config"
	"biosync/backend/internal/model"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

func main() {
	// Muat konfigurasi dari .env
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[SEEDER] Gagal memuat konfigurasi: %v", err)
	}

	// Inisialisasi koneksi database
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormLogger.Default.LogMode(gormLogger.Info),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})

	if err != nil {
		log.Fatalf("[SEEDER] Gagal koneksi ke database: %v", err)
	}

	log.Println("[SEEDER] Koneksi database berhasil")

	// Aktifkan ekstensi uuid-ossp agar fungsi uuid_generate_v4() tersedia
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\"").Error; err != nil {
		log.Fatalf("[SEEDER] Gagal mengaktifkan ekstensi uuid-ossp: %v", err)
	}
	log.Println("[SEEDER] Ekstensi uuid-ossp berhasil diaktifkan")

	// Jalankan auto-migrate sebelum seeding
	if err := db.AutoMigrate(
		&model.User{},
		&model.Device{},
		&model.APIKey{},
		&model.SensorReading{},
		&model.PredictionJob{},
		&model.Prediction{},
		&model.PredictionSummary{},
		&model.Alert{},
	); err != nil {
		log.Fatalf("[SEEDER] Gagal migrasi database: %v", err)
	}

	// Seed akun admin
	seedAdmin(db)

	// Seed akun user dummy
	userID := seedDummyUser(db)

	// Seed device dummy
	deviceIDs := seedDummyDevices(db, userID)

	// Seed sensor readings untuk setiap device
	seedSensorReadings(db, deviceIDs)

	// Seed beberapa alert contoh
	seedAlerts(db, deviceIDs)

	log.Println("[SEEDER] Seeding selesai berhasil")
}

// seedAdmin - Membuat akun admin jika belum ada
// Parameter db: Instance GORM DB
func seedAdmin(db *gorm.DB) {
	// Cek apakah admin sudah ada
	var count int64
	db.Model(&model.User{}).Where("email = ?", "admin@biosync.com").Count(&count)
	if count > 0 {
		log.Println("[SEEDER] Admin sudah ada, skip")
		return
	}

	// Hash password admin
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("[SEEDER] Gagal hash password admin: %v", err)
	}

	admin := model.User{
		ID:       uuid.New(),
		Name:     "Admin BioSync",
		Email:    "admin@biosync.com",
		Password: string(hashedPassword),
		Role:     model.RoleAdmin,
		IsActive: true,
	}

	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("[SEEDER] Gagal membuat akun admin: %v", err)
	}

	log.Printf("[SEEDER] Akun admin berhasil dibuat: %s", admin.Email)
}

// seedDummyUser - Membuat akun user dummy untuk testing
// Parameter db: Instance GORM DB
// Return: UUID user yang dibuat
func seedDummyUser(db *gorm.DB) uuid.UUID {
	var user model.User
	result := db.First(&user, "email = ?", "user@biosync.com")

	if result.Error == nil {
		log.Println("[SEEDER] User dummy sudah ada, skip")
		return user.ID
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte("user123"), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("[SEEDER] Gagal hash password user: %v", err)
	}

	newUser := model.User{
		ID:       uuid.New(),
		Name:     "User Demo",
		Email:    "user@biosync.com",
		Password: string(hashedPassword),
		Role:     model.RoleUser,
		IsActive: true,
	}

	if err := db.Create(&newUser).Error; err != nil {
		log.Fatalf("[SEEDER] Gagal membuat user dummy: %v", err)
	}

	log.Printf("[SEEDER] User dummy berhasil dibuat: %s", newUser.Email)
	return newUser.ID
}

// seedDummyDevices - Membuat beberapa device dummy untuk testing
// Parameter db: Instance GORM DB
// Parameter userID: UUID user yang akan di-assign sebagai pemilik device
// Return: slice UUID semua device yang ada
func seedDummyDevices(db *gorm.DB, userID uuid.UUID) []uuid.UUID {
	// Data device dummy
	dummyDevices := []struct {
		Code     string
		Name     string
		Location string
	}{
		{"ESP32-001", "Sensor Ruang A", "Gedung A Lantai 1"},
		{"ESP32-002", "Sensor Ruang B", "Gedung B Lantai 2"},
		{"ESP32-003", "Sensor Outdoor", "Area Parkir"},
	}

	for _, d := range dummyDevices {
		// Cek apakah device sudah ada
		var count int64
		db.Model(&model.Device{}).Where("device_code = ?", d.Code).Count(&count)
		if count > 0 {
			log.Printf("[SEEDER] Device %s sudah ada, skip", d.Code)
			continue
		}

		// ESP32-001 pakai UUID tetap agar cocok dengan wokwi/sketch.ino
		deviceID := uuid.New()
		if d.Code == "ESP32-001" {
			deviceID = uuid.MustParse("00000000-0000-0000-0000-000000000001")
		}

		device := model.Device{
			ID:         deviceID,
			DeviceCode: d.Code,
			Name:       d.Name,
			Location:   d.Location,
			IsActive:   true,
			UserID:     &userID,
		}

		if err := db.Create(&device).Error; err != nil {
			log.Printf("[SEEDER] Gagal membuat device %s: %v", d.Code, err)
			continue
		}

		log.Printf("[SEEDER] Device berhasil dibuat: %s (%s)", device.Name, device.DeviceCode)
	}

	// Kembalikan semua UUID device yang ada di DB
	var devices []model.Device
	db.Find(&devices)
	ids := make([]uuid.UUID, len(devices))
	for i, d := range devices {
		ids[i] = d.ID
	}
	return ids
}

// seedSensorReadings - Membuat data historis sensor 24 jam terakhir
// Parameter db: Instance GORM DB
// Parameter deviceIDs: slice UUID device yang akan diberi data
func seedSensorReadings(db *gorm.DB, deviceIDs []uuid.UUID) {
	for _, devID := range deviceIDs {
		// Cek apakah sudah ada data sensor untuk device ini
		var count int64
		db.Model(&model.SensorReading{}).Where("device_id = ?", devID).Count(&count)
		if count > 0 {
			log.Printf("[SEEDER] Sensor readings untuk device %s sudah ada (%d rows), skip", devID, count)
			continue
		}

		// Buat 48 titik data (setiap 30 menit selama 24 jam terakhir)
		now := time.Now()
		var readings []model.SensorReading
		for i := 48; i >= 0; i-- {
			recordedAt := now.Add(-time.Duration(i) * 30 * time.Minute)

			// Variasi nilai sensor agar tampak realistis
			mq7Base := 25.0 + float64(i%8)*3.5
			mq135Base := 95.0 + float64(i%12)*8.0
			phBase := 7.0 + float64(i%6)*0.15

			readings = append(readings, model.SensorReading{
				DeviceID:   devID,
				MQ7Value:   mq7Base,
				MQ135Value: mq135Base,
				PHValue:    phBase,
				RecordedAt: recordedAt,
			})
		}

		if err := db.Create(&readings).Error; err != nil {
			log.Printf("[SEEDER] Gagal membuat sensor readings untuk device %s: %v", devID, err)
			continue
		}
		log.Printf("[SEEDER] Berhasil membuat %d sensor readings untuk device %s", len(readings), devID)
	}
}

// seedAlerts - Membuat beberapa alert contoh
// Parameter db: Instance GORM DB
// Parameter deviceIDs: slice UUID device yang akan diberi alert
func seedAlerts(db *gorm.DB, deviceIDs []uuid.UUID) {
	if len(deviceIDs) == 0 {
		return
	}

	// Cek apakah sudah ada alert
	var count int64
	db.Model(&model.Alert{}).Count(&count)
	if count > 0 {
		log.Printf("[SEEDER] Alerts sudah ada (%d rows), skip", count)
		return
	}

	// Buat beberapa alert contoh pada device pertama
	devID := deviceIDs[0]
	alerts := []model.Alert{
		{
			ID:         uuid.New(),
			DeviceID:   devID,
			SensorType: model.SensorMQ7,
			Value:      78.5,
			Threshold:  70.0,
			Severity:   model.SeverityWarning,
		},
		{
			ID:         uuid.New(),
			DeviceID:   devID,
			SensorType: model.SensorMQ135,
			Value:      320.0,
			Threshold:  300.0,
			Severity:   model.SeverityWarning,
		},
	}

	if err := db.Create(&alerts).Error; err != nil {
		log.Printf("[SEEDER] Gagal membuat alerts: %v", err)
		return
	}
	log.Printf("[SEEDER] Berhasil membuat %d alerts contoh", len(alerts))
}
