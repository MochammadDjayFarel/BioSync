// user.go - Repository untuk semua operasi database yang berkaitan dengan tabel users

package repository

import (
	"biosync/backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserRepository - Struct yang mengelola semua query database untuk entitas User
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository - Membuat instance baru UserRepository
// Parameter db: Koneksi database GORM
// Return: pointer ke UserRepository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetAll - Mengambil semua user dengan pagination
// Parameter page: Nomor halaman (dimulai dari 1)
// Parameter limit: Jumlah data per halaman
// Return: slice User, total data, dan error jika terjadi kesalahan
func (r *UserRepository) GetAll(page, limit int) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	// Hitung total data
	if err := r.db.Model(&model.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Ambil data dengan pagination, urutkan berdasarkan created_at terbaru
	offset := (page - 1) * limit
	if err := r.db.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

// GetByID - Mengambil data user berdasarkan UUID
// Parameter id: UUID user yang dicari
// Return: data User dan error jika terjadi kesalahan
func (r *UserRepository) GetByID(id uuid.UUID) (model.User, error) {
	var user model.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

// GetByEmail - Mengambil data user berdasarkan alamat email
// Parameter email: Email user yang dicari
// Return: data User dan error jika terjadi kesalahan
func (r *UserRepository) GetByEmail(email string) (model.User, error) {
	var user model.User
	if err := r.db.First(&user, "email = ?", email).Error; err != nil {
		return model.User{}, err
	}
	return user, nil
}

// Create - Menyimpan user baru ke database
// Parameter user: Pointer ke struct User yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// Update - Memperbarui data user di database
// Parameter user: Pointer ke struct User dengan data yang sudah diperbarui
// Return: error jika terjadi kesalahan
func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// Delete - Menghapus user dari database berdasarkan ID
// Parameter id: UUID user yang akan dihapus
// Return: error jika terjadi kesalahan
func (r *UserRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&model.User{}, "id = ?", id).Error
}

// ExistsByEmail - Mengecek apakah email sudah digunakan oleh user lain
// Parameter email: Email yang akan dicek
// Parameter excludeID: UUID user yang dikecualikan dari pengecekan (untuk update)
// Return: true jika email sudah ada, false jika belum
func (r *UserRepository) ExistsByEmail(email string, excludeID *uuid.UUID) (bool, error) {
	var count int64
	query := r.db.Model(&model.User{}).Where("email = ?", email)
	if excludeID != nil {
		query = query.Where("id != ?", excludeID)
	}
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
