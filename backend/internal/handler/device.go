// device.go - Handler HTTP untuk endpoint manajemen device ESP32

package handler

import (
	"biosync/backend/internal/model"
	"biosync/backend/internal/repository"
	"biosync/backend/pkg/response"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// DeviceHandler - Struct yang mengelola semua HTTP handler untuk endpoint device
type DeviceHandler struct {
	deviceRepo *repository.DeviceRepository
}

// NewDeviceHandler - Membuat instance baru DeviceHandler
func NewDeviceHandler(deviceRepo *repository.DeviceRepository) *DeviceHandler {
	return &DeviceHandler{deviceRepo: deviceRepo}
}

// GetAll - Mengambil daftar device dengan pagination
// GET /api/v1/devices
func (h *DeviceHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var userIDFilter *uuid.UUID
	activeOnly := false
	role, _ := c.Locals("user_role").(string)

	if role == "" {
		activeOnly = true
	} else if role != model.RoleAdmin {
		userIDStr, _ := c.Locals("user_id").(string)
		uid, err := uuid.Parse(userIDStr)
		if err == nil {
			userIDFilter = &uid
		}
	}

	devices, total, err := h.deviceRepo.GetAll(page, limit, userIDFilter, activeOnly)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data device")
	}

	type DeviceResponse struct {
		ID         uuid.UUID  `json:"id"`
		DeviceCode string     `json:"device_code"`
		Name       string     `json:"name"`
		Location   string     `json:"location"`
		IsActive   bool       `json:"is_active"`
		UserID     *uuid.UUID `json:"user_id"`
		UserName   string     `json:"user_name"`
		CreatedAt  time.Time  `json:"created_at"`
	}

	deviceResponses := make([]DeviceResponse, len(devices))
	for i, d := range devices {
		dr := DeviceResponse{
			ID:         d.ID,
			DeviceCode: d.DeviceCode,
			Name:       d.Name,
			Location:   d.Location,
			IsActive:   d.IsActive,
			UserID:     d.UserID,
			CreatedAt:  d.CreatedAt,
		}
		if d.User != nil {
			dr.UserName = d.User.Name
		}
		deviceResponses[i] = dr
	}

	return response.SuccessList(c, fiber.StatusOK, deviceResponses, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// GetByID - Mengambil detail device berdasarkan ID
// GET /api/v1/devices/:id
func (h *DeviceHandler) GetByID(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID tidak valid")
	}

	device, err := h.deviceRepo.GetByID(deviceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Device tidak ditemukan")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data device")
	}

	role, _ := c.Locals("user_role").(string)
	if role == "" {
		if !device.IsActive {
			return response.Error(c, fiber.StatusForbidden, "Akses ditolak")
		}
	} else if role != model.RoleAdmin {
		userIDStr, _ := c.Locals("user_id").(string)
		if device.UserID == nil || device.UserID.String() != userIDStr {
			return response.Error(c, fiber.StatusForbidden, "Akses ditolak")
		}
	}

	type DeviceDetailResponse struct {
		ID         uuid.UUID  `json:"id"`
		DeviceCode string     `json:"device_code"`
		Name       string     `json:"name"`
		Location   string     `json:"location"`
		IsActive   bool       `json:"is_active"`
		UserID     *uuid.UUID `json:"user_id"`
		UserName   string     `json:"user_name"`
		CreatedAt  time.Time  `json:"created_at"`
	}

	resp := DeviceDetailResponse{
		ID:         device.ID,
		DeviceCode: device.DeviceCode,
		Name:       device.Name,
		Location:   device.Location,
		IsActive:   device.IsActive,
		UserID:     device.UserID,
		CreatedAt:  device.CreatedAt,
	}
	if device.User != nil {
		resp.UserName = device.User.Name
	}

	return response.Success(c, fiber.StatusOK, resp, "OK")
}

// Create - Membuat device baru beserta API key-nya (hanya admin)
// POST /api/v1/devices
func (h *DeviceHandler) Create(c *fiber.Ctx) error {
	type CreateDeviceRequest struct {
		DeviceCode string    `json:"device_code"`
		Name       string    `json:"name"`
		Location   string    `json:"location"`
		UserID     uuid.UUID `json:"user_id"`
	}

	var req CreateDeviceRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	if req.DeviceCode == "" || req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "device_code dan name wajib diisi")
	}

	exists, err := h.deviceRepo.ExistsByCode(req.DeviceCode)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memvalidasi device code")
	}
	if exists {
		return response.Error(c, fiber.StatusConflict, "Device code sudah digunakan")
	}

	userID := req.UserID
	device := &model.Device{
		ID:         uuid.New(),
		DeviceCode: req.DeviceCode,
		Name:       req.Name,
		Location:   req.Location,
		IsActive:   true,
		UserID:     &userID,
	}

	if err := h.deviceRepo.Create(device); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat device")
	}

	rawKey, apiKey, err := generateAPIKey(device.ID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat API key")
	}

	if err := h.deviceRepo.CreateAPIKey(apiKey); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menyimpan API key")
	}

	type CreateDeviceResponse struct {
		ID         uuid.UUID  `json:"id"`
		DeviceCode string     `json:"device_code"`
		Name       string     `json:"name"`
		Location   string     `json:"location"`
		IsActive   bool       `json:"is_active"`
		UserID     *uuid.UUID `json:"user_id"`
		APIKey     string     `json:"api_key"`
		CreatedAt  time.Time  `json:"created_at"`
	}

	return response.Success(c, fiber.StatusCreated, CreateDeviceResponse{
		ID:         device.ID,
		DeviceCode: device.DeviceCode,
		Name:       device.Name,
		Location:   device.Location,
		IsActive:   device.IsActive,
		UserID:     device.UserID,
		APIKey:     rawKey,
		CreatedAt:  device.CreatedAt,
	}, "Device berhasil dibuat")
}

// Update - Memperbarui data device (hanya admin)
// PUT /api/v1/devices/:id
func (h *DeviceHandler) Update(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID tidak valid")
	}

	type UpdateDeviceRequest struct {
		Name     string    `json:"name"`
		Location string    `json:"location"`
		IsActive *bool     `json:"is_active"`
		UserID   uuid.UUID `json:"user_id"`
	}

	var req UpdateDeviceRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format request tidak valid")
	}

	device, err := h.deviceRepo.GetByID(deviceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Device tidak ditemukan")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data device")
	}

	if req.Name != "" {
		device.Name = req.Name
	}
	if req.Location != "" {
		device.Location = req.Location
	}
	if req.IsActive != nil {
		device.IsActive = *req.IsActive
	}
	if req.UserID != uuid.Nil {
		device.UserID = &req.UserID
	}
	device.UpdatedAt = time.Now().UTC()

	if err := h.deviceRepo.Update(&device); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengupdate device")
	}

	return response.Success(c, fiber.StatusOK, device, "Device berhasil diupdate")
}

// Delete - Menonaktifkan device (soft delete, hanya admin)
// DELETE /api/v1/devices/:id
func (h *DeviceHandler) Delete(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID tidak valid")
	}

	_, err = h.deviceRepo.GetByID(deviceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Device tidak ditemukan")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data device")
	}

	if err := h.deviceRepo.SoftDelete(deviceID); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menonaktifkan device")
	}

	return response.Success(c, fiber.StatusOK, nil, "Device berhasil dinonaktifkan")
}

// generateAPIKey - Menghasilkan API key acak untuk autentikasi ESP32
func generateAPIKey(deviceID uuid.UUID) (string, *model.APIKey, error) {
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", nil, fmt.Errorf("gagal generate random bytes: %w", err)
	}

	rawKey := "biosync_" + hex.EncodeToString(randomBytes)
	prefix := rawKey[:12]

	hashedKey, err := bcrypt.GenerateFromPassword([]byte(rawKey), bcrypt.DefaultCost)
	if err != nil {
		return "", nil, fmt.Errorf("gagal hash API key: %w", err)
	}

	apiKey := &model.APIKey{
		ID:        uuid.New(),
		DeviceID:  deviceID,
		KeyHash:   string(hashedKey),
		KeyPrefix: prefix,
		IsActive:  true,
	}

	return rawKey, apiKey, nil
}
