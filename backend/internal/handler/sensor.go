// sensor.go - Handler HTTP untuk endpoint pembacaan data sensor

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
	"gorm.io/gorm"
)

// SensorHandler - Struct yang mengelola semua HTTP handler untuk endpoint sensor readings
type SensorHandler struct {
	sensorRepo *repository.SensorReadingRepository
	deviceRepo *repository.DeviceRepository
}

// NewSensorHandler - Membuat instance baru SensorHandler
func NewSensorHandler(sensorRepo *repository.SensorReadingRepository, deviceRepo *repository.DeviceRepository) *SensorHandler {
	return &SensorHandler{
		sensorRepo: sensorRepo,
		deviceRepo: deviceRepo,
	}
}

// GetReadings - Mengambil data sensor device dengan filter waktu opsional
// GET /api/v1/devices/:id/readings
func (h *SensorHandler) GetReadings(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID device tidak valid")
	}

	if err := h.checkDeviceAccess(c, deviceID); err != nil {
		return err
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "288"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 1000 {
		limit = 288
	}

	var from, to time.Time
	if fromStr := c.Query("from"); fromStr != "" {
		from, err = time.Parse(time.RFC3339, fromStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Format parameter 'from' tidak valid, gunakan ISO 8601 UTC")
		}
	}
	if toStr := c.Query("to"); toStr != "" {
		to, err = time.Parse(time.RFC3339, toStr)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Format parameter 'to' tidak valid, gunakan ISO 8601 UTC")
		}
	}

	readings, total, err := h.sensorRepo.GetByDevice(deviceID, from, to, page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data sensor")
	}

	return response.SuccessList(c, fiber.StatusOK, readings, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// GetLatest - Mengambil data sensor terbaru dari device tertentu
// GET /api/v1/devices/:id/readings/latest
func (h *SensorHandler) GetLatest(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID device tidak valid")
	}

	if err := h.checkDeviceAccess(c, deviceID); err != nil {
		return err
	}

	reading, err := h.sensorRepo.GetLatest(deviceID)
	if err != nil {
		// errors.Is() untuk GORM v2 — ini yang benar, bukan == gorm.ErrRecordNotFound
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Belum ada data sensor untuk device ini")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data sensor terbaru")
	}

	return response.Success(c, fiber.StatusOK, reading, "OK")
}

// checkDeviceAccess - Validasi device ada dan user punya akses
func (h *SensorHandler) checkDeviceAccess(c *fiber.Ctx, deviceID uuid.UUID) error {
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
		return nil
	}

	if role == model.RoleAdmin {
		return nil
	}

	userIDStr, _ := c.Locals("user_id").(string)
	if device.UserID == nil || device.UserID.String() != userIDStr {
		return response.Error(c, fiber.StatusForbidden, "Akses ditolak")
	}

	return nil
}
