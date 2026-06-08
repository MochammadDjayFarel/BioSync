// alert.go - Repository untuk semua operasi database pada tabel alerts

package repository

import (
	"biosync/backend/internal/model"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AlertRepository - Struct yang mengelola semua query database untuk entitas Alert
type AlertRepository struct {
	db *gorm.DB
}

// NewAlertRepository - Membuat instance baru AlertRepository
// Parameter db: Koneksi database GORM
// Return: pointer ke AlertRepository
func NewAlertRepository(db *gorm.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// GetAll - Mengambil semua alert aktif (belum di-resolve) dengan pagination
// Parameter page: Nomor halaman
// Parameter limit: Jumlah data per halaman
// Return: slice Alert, total data, dan error jika terjadi kesalahan
func (r *AlertRepository) GetAll(page, limit int) ([]model.Alert, int64, error) {
	var alerts []model.Alert
	var total int64

	query := r.db.Model(&model.Alert{}).Preload("Device").Where("resolved_at IS NULL")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&alerts).Error; err != nil {
		return nil, 0, err
	}

	return alerts, total, nil
}

// GetByDevice - Mengambil semua alert aktif untuk device tertentu
// Parameter deviceID: UUID device yang dicari
// Parameter page: Nomor halaman
// Parameter limit: Jumlah data per halaman
// Return: slice Alert, total data, dan error jika terjadi kesalahan
func (r *AlertRepository) GetByDevice(deviceID uuid.UUID, page, limit int) ([]model.Alert, int64, error) {
	var alerts []model.Alert
	var total int64

	query := r.db.Model(&model.Alert{}).Preload("Device").
		Where("device_id = ? AND resolved_at IS NULL", deviceID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&alerts).Error; err != nil {
		return nil, 0, err
	}

	return alerts, total, nil
}

// GetByID - Mengambil data alert berdasarkan UUID
// Parameter id: UUID alert yang dicari
// Return: data Alert dan error jika terjadi kesalahan
func (r *AlertRepository) GetByID(id uuid.UUID) (model.Alert, error) {
	var alert model.Alert
	if err := r.db.First(&alert, "id = ?", id).Error; err != nil {
		return model.Alert{}, err
	}
	return alert, nil
}

// Create - Menyimpan alert baru ke database
// Parameter alert: Pointer ke struct Alert yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *AlertRepository) Create(alert *model.Alert) error {
	return r.db.Create(alert).Error
}

// Resolve - Mengisi resolved_at untuk menandai alert sudah ditangani
// Parameter id: UUID alert yang akan di-resolve
// Return: data Alert yang sudah di-resolve dan error jika terjadi kesalahan
func (r *AlertRepository) Resolve(id uuid.UUID) (model.Alert, error) {
	now := time.Now().UTC()
	if err := r.db.Model(&model.Alert{}).Where("id = ?", id).Update("resolved_at", now).Error; err != nil {
		return model.Alert{}, err
	}

	return r.GetByID(id)
}
