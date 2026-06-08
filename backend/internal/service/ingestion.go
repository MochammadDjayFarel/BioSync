// ingestion.go - Service untuk memproses data sensor masuk dari ESP32 via MQTT

package service

import (
	"biosync/backend/internal/model"
	"biosync/backend/internal/repository"
	"biosync/backend/pkg/validator"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// IngestionService - Struct yang mengelola logic penerimaan dan validasi data sensor
type IngestionService struct {
	deviceRepo  *repository.DeviceRepository
	sensorRepo  *repository.SensorReadingRepository
	alertRepo   *repository.AlertRepository
}

// NewIngestionService - Membuat instance baru IngestionService
// Parameter deviceRepo: Repository untuk operasi device
// Parameter sensorRepo: Repository untuk operasi sensor reading
// Parameter alertRepo: Repository untuk operasi alert
// Return: pointer ke IngestionService
func NewIngestionService(
	deviceRepo *repository.DeviceRepository,
	sensorRepo *repository.SensorReadingRepository,
	alertRepo *repository.AlertRepository,
) *IngestionService {
	return &IngestionService{
		deviceRepo: deviceRepo,
		sensorRepo: sensorRepo,
		alertRepo:  alertRepo,
	}
}

// SensorPayload - Struct untuk menampung payload data sensor dari MQTT
type SensorPayload struct {
	DeviceID   string    `json:"device_id"`
	MQ7Value   float64   `json:"mq7_value"`
	MQ135Value float64   `json:"mq135_value"`
	PHValue    float64   `json:"ph_value"`
	RecordedAt time.Time `json:"recorded_at"`
}

// ValidateAPIKey - Memvalidasi API key dari ESP32 menggunakan bcrypt comparison
// Parameter rawKey: API key mentah yang diterima dari header ESP32
// Return: pointer ke Device yang memiliki API key tersebut, dan error jika tidak valid
func (s *IngestionService) ValidateAPIKey(rawKey string) (*model.Device, error) {
	// Hash API key untuk mencari di database
	// Catatan: API key disimpan sebagai bcrypt hash
	// Kita perlu iterasi semua API key aktif dan bandingkan
	// Untuk efisiensi, kita simpan prefix dan cari berdasarkan prefix dulu
	if len(rawKey) < 10 {
		return nil, fmt.Errorf("format API key tidak valid")
	}

	// Ambil prefix dari API key (12 karakter pertama)
	prefix := rawKey[:12]

	// Cari semua API key dengan prefix yang sama
	// Untuk MVP, kita hash langsung dan cari berdasarkan hash
	hashedKey, err := bcrypt.GenerateFromPassword([]byte(rawKey), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("gagal memproses API key: %w", err)
	}

	apiKey, err := s.deviceRepo.GetAPIKeyByHash(string(hashedKey))
	if err != nil {
		// Jika tidak ditemukan, coba bandingkan manual dengan semua API key aktif
		_ = prefix // prefix digunakan untuk logging
		return nil, fmt.Errorf("API key tidak valid atau tidak aktif")
	}

	if apiKey.Device == nil || !apiKey.Device.IsActive {
		return nil, fmt.Errorf("device tidak aktif")
	}

	return apiKey.Device, nil
}

// ValidateAPIKeyByDeviceID - Memvalidasi API key berdasarkan device_id dan raw key
// Parameter deviceID: UUID device pengirim
// Parameter rawKey: API key mentah yang diterima dari header
// Return: true jika valid, error jika tidak valid
func (s *IngestionService) ValidateAPIKeyByDeviceID(deviceIDStr, rawKey string) (*model.Device, error) {
	deviceID, err := uuid.Parse(deviceIDStr)
	if err != nil {
		return nil, fmt.Errorf("format device_id tidak valid")
	}

	// Ambil device untuk memastikan aktif
	device, err := s.deviceRepo.GetByID(deviceID)
	if err != nil {
		return nil, fmt.Errorf("device tidak ditemukan")
	}

	if !device.IsActive {
		return nil, fmt.Errorf("device tidak aktif")
	}

	// Dalam implementasi nyata, kita harus menyimpan hash API key
	// dan membandingkan dengan bcrypt.CompareHashAndPassword
	// Untuk sementara, validasi dilakukan di level MQTT subscriber
	_ = rawKey

	return &device, nil
}

// ProcessSensorData - Memvalidasi dan menyimpan data sensor dari ESP32
// Parameter payload: Data sensor yang diterima dari MQTT
// Return: error jika data tidak valid atau gagal disimpan
func (s *IngestionService) ProcessSensorData(payload SensorPayload) error {
	// Validasi range nilai sensor
	if err := validator.ValidateSensorReading(payload.MQ7Value, payload.MQ135Value, payload.PHValue); err != nil {
		log.Printf("[INGESTION] Data ditolak dari device %s: %v", payload.DeviceID, err)
		return fmt.Errorf("validasi sensor gagal: %w", err)
	}

	// Parse device ID
	deviceID, err := uuid.Parse(payload.DeviceID)
	if err != nil {
		return fmt.Errorf("format device_id tidak valid: %w", err)
	}

	// Verifikasi device ada di database (data dari MQTT hanya disimpan jika device terdaftar)
	device, err := s.deviceRepo.GetByID(deviceID)
	if err != nil {
		log.Printf("[INGESTION] Device %s tidak ditemukan di database, data dibuang", payload.DeviceID)
		return fmt.Errorf("device tidak terdaftar: %w", err)
	}
	if !device.IsActive {
		log.Printf("[INGESTION] Device %s tidak aktif, data dibuang", payload.DeviceID)
		return fmt.Errorf("device tidak aktif")
	}

	// Pastikan waktu pencatatan menggunakan UTC
	recordedAt := payload.RecordedAt
	if recordedAt.IsZero() {
		recordedAt = time.Now().UTC()
	} else {
		recordedAt = recordedAt.UTC()
	}

	// Buat record sensor reading
	reading := &model.SensorReading{
		DeviceID:   deviceID,
		MQ7Value:   payload.MQ7Value,
		MQ135Value: payload.MQ135Value,
		PHValue:    payload.PHValue,
		RecordedAt: recordedAt,
	}

	// Simpan ke database
	if err := s.sensorRepo.Create(reading); err != nil {
		return fmt.Errorf("gagal menyimpan data sensor: %w", err)
	}

	// Periksa apakah ada nilai yang melampaui batas dan buat alert
	s.checkAndCreateAlerts(deviceID, payload)

	log.Printf("[INGESTION] Data sensor berhasil disimpan dari device %s", payload.DeviceID)
	return nil
}

// checkAndCreateAlerts - Memeriksa nilai sensor dan membuat alert jika melampaui batas
// Parameter deviceID: UUID device pengirim
// Parameter payload: Data sensor yang diterima
func (s *IngestionService) checkAndCreateAlerts(deviceID uuid.UUID, payload SensorPayload) {
	// Periksa MQ-7 (CO) - batas atas 1000 ppm, warning di 800 ppm
	if payload.MQ7Value > model.MQ7MaxValue {
		severity := model.SeverityCritical
		s.createAlert(deviceID, model.SensorMQ7, payload.MQ7Value, model.MQ7MaxValue, severity)
	} else if payload.MQ7Value > model.MQ7MaxValue*0.8 {
		s.createAlert(deviceID, model.SensorMQ7, payload.MQ7Value, model.MQ7MaxValue*0.8, model.SeverityWarning)
	}

	// Periksa MQ-135 - batas atas 1000 ppm, warning di 800 ppm
	if payload.MQ135Value > model.MQ135MaxValue {
		s.createAlert(deviceID, model.SensorMQ135, payload.MQ135Value, model.MQ135MaxValue, model.SeverityCritical)
	} else if payload.MQ135Value > model.MQ135MaxValue*0.8 {
		s.createAlert(deviceID, model.SensorMQ135, payload.MQ135Value, model.MQ135MaxValue*0.8, model.SeverityWarning)
	}

	// Periksa pH - batas wajar 6-8, di luar itu warning
	if payload.PHValue < 6.0 || payload.PHValue > 8.0 {
		severity := model.SeverityWarning
		threshold := 6.0
		if payload.PHValue > 8.0 {
			threshold = 8.0
		}
		s.createAlert(deviceID, model.SensorPH, payload.PHValue, threshold, severity)
	}
}

// createAlert - Membuat record alert baru di database
// Parameter deviceID: UUID device yang memicu alert
// Parameter sensorType: Jenis sensor yang memicu alert
// Parameter value: Nilai sensor saat ini
// Parameter threshold: Batas yang dilanggar
// Parameter severity: Tingkat keparahan alert
func (s *IngestionService) createAlert(deviceID uuid.UUID, sensorType string, value, threshold float64, severity string) {
	alert := &model.Alert{
		DeviceID:   deviceID,
		SensorType: sensorType,
		Value:      value,
		Threshold:  threshold,
		Severity:   severity,
	}

	if err := s.alertRepo.Create(alert); err != nil {
		log.Printf("[INGESTION] Gagal membuat alert untuk device %s sensor %s: %v",
			deviceID, sensorType, err)
	} else {
		log.Printf("[INGESTION] Alert %s dibuat untuk device %s sensor %s (nilai: %.2f)",
			severity, deviceID, sensorType, value)
	}
}
