// user.go - Handler HTTP untuk endpoint manajemen user (hanya admin)

package handler

import (
	"biosync/backend/internal/model"
	"biosync/backend/internal/repository"
	"biosync/backend/pkg/response"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserHandler - Struct yang mengelola semua HTTP handler untuk endpoint user
type UserHandler struct {
	userRepo *repository.UserRepository
}

// NewUserHandler - Membuat instance baru UserHandler
// Parameter userRepo: Repository untuk operasi database user
// Return: pointer ke UserHandler
func NewUserHandler(userRepo *repository.UserRepository) *UserHandler {
	return &UserHandler{userRepo: userRepo}
}

// GetAll - Mengambil daftar semua user dengan pagination
// GET /api/v1/users
func (h *UserHandler) GetAll(c *fiber.Ctx) error {
	// Ambil parameter pagination dari query string
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	// Pastikan nilai valid
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	users, total, err := h.userRepo.GetAll(page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data user")
	}

	return response.SuccessList(c, fiber.StatusOK, users, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// Create - Membuat user baru (hanya admin)
// POST /api/v1/users
func (h *UserHandler) Create(c *fiber.Ctx) error {
	// Struct request untuk membuat user baru
	type CreateUserRequest struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	// Validasi field wajib
	if req.Name == "" || req.Email == "" || req.Password == "" {
		return response.Error(c, fiber.StatusBadRequest, "Nama, email, dan password wajib diisi")
	}

	// Validasi role yang diizinkan
	if req.Role != model.RoleAdmin && req.Role != model.RoleUser {
		req.Role = model.RoleUser // Default ke user jika tidak valid
	}

	// Cek apakah email sudah digunakan
	exists, err := h.userRepo.ExistsByEmail(req.Email, nil)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memvalidasi email")
	}
	if exists {
		return response.Error(c, fiber.StatusBadRequest, "Email sudah digunakan")
	}

	// Hash password dengan bcrypt sebelum disimpan
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memproses password")
	}

	// Buat record user baru
	user := &model.User{
		ID:       uuid.New(),
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     req.Role,
		IsActive: true,
	}

	if err := h.userRepo.Create(user); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat user")
	}

	return response.Success(c, fiber.StatusCreated, user, "User berhasil dibuat")
}

// Update - Memperbarui data user yang ada
// PUT /api/v1/users/:id
func (h *UserHandler) Update(c *fiber.Ctx) error {
	// Parse UUID dari path parameter
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID tidak valid")
	}

	// Struct request untuk update user
	type UpdateUserRequest struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		IsActive *bool  `json:"is_active"`
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	// Ambil data user yang ada dari database
	user, err := h.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "User tidak ditemukan")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data user")
	}

	// Cek apakah email baru sudah digunakan oleh user lain
	if req.Email != "" && req.Email != user.Email {
		exists, err := h.userRepo.ExistsByEmail(req.Email, &userID)
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, "Gagal memvalidasi email")
		}
		if exists {
			return response.Error(c, fiber.StatusBadRequest, "Email sudah digunakan")
		}
		user.Email = req.Email
	}

	// Update field yang diberikan
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}
	user.UpdatedAt = time.Now().UTC()

	if err := h.userRepo.Update(&user); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengupdate user")
	}

	return response.Success(c, fiber.StatusOK, user, "User berhasil diupdate")
}

// Delete - Menghapus user dari database
// DELETE /api/v1/users/:id
func (h *UserHandler) Delete(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID tidak valid")
	}

	// Pastikan user ada sebelum dihapus
	_, err = h.userRepo.GetByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "User tidak ditemukan")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data user")
	}

	if err := h.userRepo.Delete(userID); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus user")
	}

	return response.Success(c, fiber.StatusOK, nil, "User berhasil dihapus")
}
