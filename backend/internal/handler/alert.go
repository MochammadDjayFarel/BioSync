// alert.go - Handler HTTP untuk endpoint manajemen alert sensor

package handler

import (
	"biosync/backend/internal/model"
	"biosync/backend/internal/repository"
	"biosync/backend/pkg/response"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AlertHandler - Struct yang mengelola semua HTTP handler untuk endpoint alert
type AlertHandler struct {
	alertRepo  *repository.AlertRepository
	deviceRepo *repository.DeviceRepository
}

// NewAlertHandler - Membuat instance baru AlertHandler
func NewAlertHandler(alertRepo *repository.AlertRepository, deviceRepo *repository.DeviceRepository) *AlertHandler {
	return &AlertHandler{
		alertRepo:  alertRepo,
		deviceRepo: deviceRepo,
	}
}

// GetAll - Mengambil semua alert aktif (belum di-resolve), hanya admin
// GET /api/v1/alerts
func (h *AlertHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	alerts, total, err := h.alertRepo.GetAll(page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data alert")
	}

	type AlertResponse struct {
		ID         uuid.UUID `json:"id"`
		DeviceID   uuid.UUID `json:"device_id"`
		DeviceName string    `json:"device_name"`
		SensorType string    `json:"sensor_type"`
		Value      float64   `json:"value"`
		Threshold  float64   `json:"threshold"`
		Severity   string    `json:"severity"`
		ResolvedAt *string   `json:"resolved_at"`
		CreatedAt  string    `json:"created_at"`
	}

	alertResponses := make([]AlertResponse, len(alerts))
	for i, a := range alerts {
		ar := AlertResponse{
			ID:         a.ID,
			DeviceID:   a.DeviceID,
			SensorType: a.SensorType,
			Value:      a.Value,
			Threshold:  a.Threshold,
			Severity:   a.Severity,
			CreatedAt:  a.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
		if a.Device != nil {
			ar.DeviceName = a.Device.Name
		}
		if a.ResolvedAt != nil {
			resolvedStr := a.ResolvedAt.Format("2006-01-02T15:04:05Z")
			ar.ResolvedAt = &resolvedStr
		}
		alertResponses[i] = ar
	}

	return response.SuccessList(c, fiber.StatusOK, alertResponses, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// GetByDevice - Mengambil semua alert aktif untuk device tertentu
// GET /api/v1/devices/:id/alerts
func (h *AlertHandler) GetByDevice(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID device tidak valid")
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

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	alerts, total, err := h.alertRepo.GetByDevice(deviceID, page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data alert")
	}

	return response.SuccessList(c, fiber.StatusOK, alerts, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// Resolve - Menandai alert sebagai sudah ditangani (hanya admin)
// PATCH /api/v1/alerts/:id/resolve
func (h *AlertHandler) Resolve(c *fiber.Ctx) error {
	alertID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID alert tidak valid")
	}

	alert, err := h.alertRepo.GetByID(alertID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Alert tidak ditemukan")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data alert")
	}

	if alert.ResolvedAt != nil {
		return response.Error(c, fiber.StatusBadRequest, "Alert sudah di-resolve sebelumnya")
	}

	resolvedAlert, err := h.alertRepo.Resolve(alertID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal me-resolve alert")
	}

	type ResolveResponse struct {
		ID         uuid.UUID `json:"id"`
		ResolvedAt string    `json:"resolved_at"`
	}

	resolvedAtStr := ""
	if resolvedAlert.ResolvedAt != nil {
		resolvedAtStr = resolvedAlert.ResolvedAt.Format("2006-01-02T15:04:05Z")
	}

	return response.Success(c, fiber.StatusOK, ResolveResponse{
		ID:         resolvedAlert.ID,
		ResolvedAt: resolvedAtStr,
	}, "Alert berhasil di-resolve")
}
