// sensor_reading.go - Repository untuk semua operasi database pada tabel sensor_readings

package repository

import (
	"biosync/backend/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// SensorReadingRepository - Struct yang mengelola semua query database untuk entitas SensorReading
type SensorReadingRepository struct {
	db *gorm.DB
}

// NewSensorReadingRepository - Membuat instance baru SensorReadingRepository
// Parameter db: Koneksi database GORM
// Return: pointer ke SensorReadingRepository
func NewSensorReadingRepository(db *gorm.DB) *SensorReadingRepository {
	return &SensorReadingRepository{db: db}
}

// GetByDevice - Mengambil data sensor suatu device dengan filter waktu opsional
// Parameter deviceID: UUID device yang dicari
// Parameter from: Waktu mulai (UTC), jika zero value maka default 24 jam terakhir
// Parameter to: Waktu akhir (UTC), jika zero value maka default sekarang
// Parameter page: Nomor halaman
// Parameter limit: Jumlah data per halaman
// Return: slice SensorReading, total data, dan error jika terjadi kesalahan
func (r *SensorReadingRepository) GetByDevice(deviceID uuid.UUID, from, to time.Time, page, limit int) ([]model.SensorReading, int64, error) {
	var readings []model.SensorReading
	var total int64

	query := r.db.Model(&model.SensorReading{}).Where("device_id = ?", deviceID)

	// Terapkan filter waktu jika diberikan
	if !from.IsZero() {
		query = query.Where("recorded_at >= ?", from)
	}
	if !to.IsZero() {
		query = query.Where("recorded_at <= ?", to)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("recorded_at DESC").Find(&readings).Error; err != nil {
		return nil, 0, err
	}

	return readings, total, nil
}

// GetLatest - Mengambil data sensor terbaru dari device tertentu
// Parameter deviceID: UUID device yang dicari
// Return: data SensorReading terbaru dan error jika terjadi kesalahan
func (r *SensorReadingRepository) GetLatest(deviceID uuid.UUID) (model.SensorReading, error) {
	var reading model.SensorReading
	if err := r.db.Where("device_id = ?", deviceID).Order("recorded_at DESC").First(&reading).Error; err != nil {
		return model.SensorReading{}, err
	}
	return reading, nil
}

// GetLast24Hours - Mengambil semua data sensor 24 jam terakhir untuk keperluan prediksi ML
// Parameter deviceID: UUID device yang dicari
// Return: slice SensorReading dan error jika terjadi kesalahan
func (r *SensorReadingRepository) GetLast24Hours(deviceID uuid.UUID) ([]model.SensorReading, error) {
	var readings []model.SensorReading
	since := time.Now().UTC().Add(-24 * time.Hour)

	if err := r.db.Where("device_id = ? AND recorded_at >= ?", deviceID, since).
		Order("recorded_at ASC").Find(&readings).Error; err != nil {
		return nil, err
	}

	return readings, nil
}

// Create - Menyimpan satu data sensor baru ke database
// Parameter reading: Pointer ke struct SensorReading yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *SensorReadingRepository) Create(reading *model.SensorReading) error {
	return r.db.Create(reading).Error
}
