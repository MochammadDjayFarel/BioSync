// device.go - Repository untuk semua operasi database yang berkaitan dengan tabel devices dan api_keys

package repository

import (
	"biosync/backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// DeviceRepository - Struct yang mengelola semua query database untuk entitas Device dan APIKey
type DeviceRepository struct {
	db *gorm.DB
}

// NewDeviceRepository - Membuat instance baru DeviceRepository
// Parameter db: Koneksi database GORM
// Return: pointer ke DeviceRepository
func NewDeviceRepository(db *gorm.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

// GetAll - Mengambil semua device dengan pagination, bisa difilter berdasarkan user_id dan status aktif
// Parameter page: Nomor halaman (dimulai dari 1)
// Parameter limit: Jumlah data per halaman
// Parameter userID: UUID user untuk filter (nil = ambil semua, untuk admin)
// Parameter activeOnly: Jika true, hanya ambil device yang is_active=true
// Return: slice Device, total data, dan error jika terjadi kesalahan
func (r *DeviceRepository) GetAll(page, limit int, userID *uuid.UUID, activeOnly ...bool) ([]model.Device, int64, error) {
	var devices []model.Device
	var total int64

	query := r.db.Model(&model.Device{}).Preload("User")

	// Filter berdasarkan user_id jika bukan admin
	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}

	// Filter berdasarkan status aktif jika diminta
	if len(activeOnly) > 0 && activeOnly[0] {
		query = query.Where("is_active = ?", true)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&devices).Error; err != nil {
		return nil, 0, err
	}

	return devices, total, nil
}

// GetByID - Mengambil data device berdasarkan UUID beserta data user yang terkait
// Parameter id: UUID device yang dicari
// Return: data Device dan error jika terjadi kesalahan
func (r *DeviceRepository) GetByID(id uuid.UUID) (model.Device, error) {
	var device model.Device
	if err := r.db.Preload("User").First(&device, "id = ?", id).Error; err != nil {
		return model.Device{}, err
	}
	return device, nil
}

// GetAllActive - Mengambil semua device yang aktif (untuk keperluan batch prediction)
// Return: slice Device aktif dan error jika terjadi kesalahan
func (r *DeviceRepository) GetAllActive() ([]model.Device, error) {
	var devices []model.Device
	if err := r.db.Where("is_active = ?", true).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

// Create - Menyimpan device baru ke database
// Parameter device: Pointer ke struct Device yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *DeviceRepository) Create(device *model.Device) error {
	return r.db.Create(device).Error
}

// Update - Memperbarui data device di database
// Parameter device: Pointer ke struct Device dengan data yang sudah diperbarui
// Return: error jika terjadi kesalahan
func (r *DeviceRepository) Update(device *model.Device) error {
	return r.db.Save(device).Error
}

// SoftDelete - Menonaktifkan device (is_active = false) tanpa menghapus dari database
// Parameter id: UUID device yang akan dinonaktifkan
// Return: error jika terjadi kesalahan
func (r *DeviceRepository) SoftDelete(id uuid.UUID) error {
	return r.db.Model(&model.Device{}).Where("id = ?", id).Update("is_active", false).Error
}

// ExistsByCode - Mengecek apakah device_code sudah digunakan
// Parameter code: Kode device yang akan dicek
// Return: true jika sudah ada, false jika belum
func (r *DeviceRepository) ExistsByCode(code string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Device{}).Where("device_code = ?", code).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// CreateAPIKey - Menyimpan API key baru untuk device ke database
// Parameter apiKey: Pointer ke struct APIKey yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *DeviceRepository) CreateAPIKey(apiKey *model.APIKey) error {
	return r.db.Create(apiKey).Error
}

// GetAPIKeyByHash - Mengambil data API key berdasarkan hash-nya untuk validasi ESP32
// Parameter keyHash: Hash dari API key yang diterima dari ESP32
// Return: data APIKey beserta Device terkait, dan error jika terjadi kesalahan
func (r *DeviceRepository) GetAPIKeyByHash(keyHash string) (model.APIKey, error) {
	var apiKey model.APIKey
	if err := r.db.Preload("Device").First(&apiKey, "key_hash = ? AND is_active = ?", keyHash, true).Error; err != nil {
		return model.APIKey{}, err
	}
	return apiKey, nil
}
