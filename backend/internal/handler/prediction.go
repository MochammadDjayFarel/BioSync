// prediction.go - Handler HTTP untuk endpoint prediksi dan prediction jobs

package handler

import (
	"biosync/backend/internal/model"
	"biosync/backend/internal/repository"
	"biosync/backend/internal/service"
	"biosync/backend/pkg/response"
	"errors"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PredictionHandler - Struct yang mengelola semua HTTP handler untuk endpoint prediction
type PredictionHandler struct {
	predictionRepo    *repository.PredictionRepository
	deviceRepo        *repository.DeviceRepository
	predictionService *service.PredictionService
	appEnv            string
}

// NewPredictionHandler - Membuat instance baru PredictionHandler
func NewPredictionHandler(
	predictionRepo *repository.PredictionRepository,
	deviceRepo *repository.DeviceRepository,
	predictionService *service.PredictionService,
	appEnv string,
) *PredictionHandler {
	return &PredictionHandler{
		predictionRepo:    predictionRepo,
		deviceRepo:        deviceRepo,
		predictionService: predictionService,
		appEnv:            appEnv,
	}
}

// GetByDevice - Mengambil semua prediksi untuk device tertentu
// GET /api/v1/devices/:id/predictions
func (h *PredictionHandler) GetByDevice(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID device tidak valid")
	}

	if err := h.checkDeviceAccess(c, deviceID); err != nil {
		return err
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	predictions, total, err := h.predictionRepo.GetByDevice(deviceID, page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data prediksi")
	}

	type PredictionResponse struct {
		ID              uuid.UUID `json:"id"`
		DeviceID        uuid.UUID `json:"device_id"`
		PredictionDate  string    `json:"prediction_date"`
		PredictedMQ7    *float64  `json:"predicted_mq7"`
		PredictedMQ135  *float64  `json:"predicted_mq135"`
		PredictedPH     *float64  `json:"predicted_ph"`
		ConfidenceScore *float64  `json:"confidence_score"`
		MLModelUsed     string    `json:"ml_model_used"`
		MLStatus        string    `json:"ml_status"`
		LLMStatus       string    `json:"llm_status"`
		Summary         string    `json:"summary"`
		CreatedAt       string    `json:"created_at"`
	}

	predResponses := make([]PredictionResponse, len(predictions))
	for i, p := range predictions {
		pr := PredictionResponse{
			ID:              p.ID,
			DeviceID:        p.DeviceID,
			PredictionDate:  p.PredictionDate.Format("2006-01-02"),
			PredictedMQ7:    p.PredictedMQ7,
			PredictedMQ135:  p.PredictedMQ135,
			PredictedPH:     p.PredictedPH,
			ConfidenceScore: p.ConfidenceScore,
			MLModelUsed:     p.MLModelUsed,
			MLStatus:        p.MLStatus,
			LLMStatus:       p.LLMStatus,
			CreatedAt:       p.CreatedAt.Format("2006-01-02T15:04:05Z"),
			Summary:         "Ringkasan tidak tersedia saat ini",
		}
		if p.Summary != nil && p.Summary.Summary != "" {
			pr.Summary = p.Summary.Summary
		}
		predResponses[i] = pr
	}

	return response.SuccessList(c, fiber.StatusOK, predResponses, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// GetLatestByDevice - Mengambil prediksi terbaru untuk device tertentu
// GET /api/v1/devices/:id/predictions/latest
func (h *PredictionHandler) GetLatestByDevice(c *fiber.Ctx) error {
	deviceID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Format ID device tidak valid")
	}

	if err := h.checkDeviceAccess(c, deviceID); err != nil {
		return err
	}

	prediction, err := h.predictionRepo.GetLatestByDevice(deviceID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 404 bukan 500 — data belum ada bukan error server
			return response.Error(c, fiber.StatusNotFound, "Belum ada prediksi untuk device ini")
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil prediksi terbaru")
	}

	summary := "Ringkasan tidak tersedia saat ini"
	if prediction.Summary != nil && prediction.Summary.Summary != "" {
		summary = prediction.Summary.Summary
	}

	type SinglePredictionResponse struct {
		ID              uuid.UUID `json:"id"`
		DeviceID        uuid.UUID `json:"device_id"`
		PredictionDate  string    `json:"prediction_date"`
		PredictedMQ7    *float64  `json:"predicted_mq7"`
		PredictedMQ135  *float64  `json:"predicted_mq135"`
		PredictedPH     *float64  `json:"predicted_ph"`
		ConfidenceScore *float64  `json:"confidence_score"`
		MLModelUsed     string    `json:"ml_model_used"`
		MLStatus        string    `json:"ml_status"`
		LLMStatus       string    `json:"llm_status"`
		Summary         string    `json:"summary"`
		CreatedAt       string    `json:"created_at"`
	}

	return response.Success(c, fiber.StatusOK, SinglePredictionResponse{
		ID:              prediction.ID,
		DeviceID:        prediction.DeviceID,
		PredictionDate:  prediction.PredictionDate.Format("2006-01-02"),
		PredictedMQ7:    prediction.PredictedMQ7,
		PredictedMQ135:  prediction.PredictedMQ135,
		PredictedPH:     prediction.PredictedPH,
		ConfidenceScore: prediction.ConfidenceScore,
		MLModelUsed:     prediction.MLModelUsed,
		MLStatus:        prediction.MLStatus,
		LLMStatus:       prediction.LLMStatus,
		Summary:         summary,
		CreatedAt:       prediction.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, "OK")
}

// GetJobs - Mengambil daftar semua prediction jobs (hanya admin)
// GET /api/v1/predictions/jobs
func (h *PredictionHandler) GetJobs(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	jobs, total, err := h.predictionRepo.GetAllJobs(page, limit)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data prediction jobs")
	}

	return response.SuccessList(c, fiber.StatusOK, jobs, response.Meta{
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, "OK")
}

// TriggerBatchPrediction - Memicu batch prediction secara manual (hanya development)
// POST /api/v1/admin/predictions/trigger
func (h *PredictionHandler) TriggerBatchPrediction(c *fiber.Ctx) error {
	if h.appEnv != "development" {
		return response.Error(c, fiber.StatusForbidden, "Endpoint ini hanya tersedia di mode development")
	}

	go func() {
		jobID, err := h.predictionService.RunBatchPrediction()
		if err != nil {
			return
		}
		_ = jobID
	}()

	devices, err := h.deviceRepo.GetAllActive()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil data device")
	}

	type TriggerResponse struct {
		Status       string `json:"status"`
		TotalDevices int    `json:"total_devices"`
	}

	return response.Success(c, fiber.StatusOK, TriggerResponse{
		Status:       "running",
		TotalDevices: len(devices),
	}, "Batch prediction berhasil ditrigger")
}

// ClearFallbackSummaries - Hapus semua summary yang masih fallback text
// sehingga batch prediction berikutnya bisa generate ulang dengan Gemini
// DELETE /api/v1/admin/predictions/clear-fallback
func (h *PredictionHandler) ClearFallbackSummaries(c *fiber.Ctx) error {
	deleted, err := h.predictionRepo.DeleteFallbackSummaries()
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus fallback summaries")
	}

	type ClearResponse struct {
		Deleted int64  `json:"deleted"`
		Message string `json:"message"`
	}

	return response.Success(c, fiber.StatusOK, ClearResponse{
		Deleted: deleted,
		Message: "Jalankan batch prediction trigger untuk regenerate summary dengan Gemini",
	}, "Fallback summaries berhasil dihapus")
}

// checkDeviceAccess - Validasi device ada dan user punya akses
func (h *PredictionHandler) checkDeviceAccess(c *fiber.Ctx, deviceID uuid.UUID) error {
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
