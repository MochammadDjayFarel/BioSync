// prediction.go - Service yang mengelola logic batch prediction ML untuk semua device

package service

import (
	"biosync/backend/internal/model"
	"biosync/backend/internal/repository"
	"biosync/backend/pkg/llm"
	"context"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
)

// PredictionService - Struct yang mengelola logic batch prediction
type PredictionService struct {
	deviceRepo     *repository.DeviceRepository
	sensorRepo     *repository.SensorReadingRepository
	predictionRepo *repository.PredictionRepository
	llmClient      *llm.Client
}

// NewPredictionService - Membuat instance baru PredictionService
// Parameter deviceRepo: Repository untuk operasi device
// Parameter sensorRepo: Repository untuk operasi sensor reading
// Parameter predictionRepo: Repository untuk operasi prediction
// Parameter llmClient: Client untuk berkomunikasi dengan Python Engine
// Return: pointer ke PredictionService
func NewPredictionService(
	deviceRepo *repository.DeviceRepository,
	sensorRepo *repository.SensorReadingRepository,
	predictionRepo *repository.PredictionRepository,
	llmClient *llm.Client,
) *PredictionService {
	return &PredictionService{
		deviceRepo:     deviceRepo,
		sensorRepo:     sensorRepo,
		predictionRepo: predictionRepo,
		llmClient:      llmClient,
	}
}

// RunBatchPrediction - Menjalankan proses batch prediction untuk semua device aktif
// Menggunakan worker pool dengan maksimal 50 goroutine paralel
// Return: UUID job yang dibuat dan error jika terjadi kesalahan
func (s *PredictionService) RunBatchPrediction() (uuid.UUID, error) {
	now := time.Now().UTC()

	// Buat record prediction job baru dengan status pending
	job := &model.PredictionJob{
		ScheduledAt: now,
		Status:      model.StatusPending,
	}

	if err := s.predictionRepo.CreateJob(job); err != nil {
		return uuid.Nil, err
	}

	// Ambil semua device aktif
	devices, err := s.deviceRepo.GetAllActive()
	if err != nil {
		job.Status = model.StatusFailed
		errMsg := "gagal mengambil daftar device: " + err.Error()
		job.ErrorLog = &errMsg
		s.predictionRepo.UpdateJob(job)
		return job.ID, err
	}

	// Update job dengan total device dan ubah status ke running
	startedAt := time.Now().UTC()
	job.StartedAt = &startedAt
	job.Status = model.StatusRunning
	job.TotalDevices = len(devices)
	s.predictionRepo.UpdateJob(job)

	log.Printf("[PREDICTION] Batch prediction dimulai, total %d device", len(devices))

	// Jalankan worker pool dengan maksimal 50 goroutine
	const maxWorkers = 50
	semaphore := make(chan struct{}, maxWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	processedCount := 0

	for _, device := range devices {
		wg.Add(1)
		semaphore <- struct{}{} // Ambil slot worker

		go func(dev model.Device) {
			defer wg.Done()
			defer func() { <-semaphore }() // Kembalikan slot worker

			// Proses prediksi untuk satu device
			if err := s.processSingleDevice(dev, job.ID); err != nil {
				log.Printf("[PREDICTION] Gagal proses device %s (%s): %v", dev.DeviceCode, dev.ID, err)
			}

			// Update counter yang sudah diproses dengan thread-safe
			mu.Lock()
			processedCount++
			job.Processed = processedCount
			s.predictionRepo.UpdateJob(job)
			mu.Unlock()
		}(device)
	}

	// Tunggu semua goroutine selesai
	wg.Wait()

	// Update job menjadi done
	finishedAt := time.Now().UTC()
	job.FinishedAt = &finishedAt
	job.Status = model.StatusDone
	job.Processed = processedCount
	s.predictionRepo.UpdateJob(job)

	log.Printf("[PREDICTION] Batch prediction selesai, %d/%d device berhasil diproses",
		processedCount, len(devices))

	return job.ID, nil
}

// processSingleDevice - Menjalankan prediksi untuk satu device
// Mengambil data sensor 24 jam, mengirim ke Python Engine, dan menyimpan hasilnya
// Parameter device: Data device yang akan diproses
// Parameter jobID: UUID job yang sedang berjalan
// Return: error jika terjadi kesalahan
func (s *PredictionService) processSingleDevice(device model.Device, jobID uuid.UUID) error {
	// Ambil data sensor 24 jam terakhir
	readings, err := s.sensorRepo.GetLast24Hours(device.ID)
	if err != nil {
		return err
	}

	// Kalau tidak ada data sama sekali, lewati device ini
	if len(readings) == 0 {
		log.Printf("[PREDICTION] Device %s tidak memiliki data sensor, dilewati", device.DeviceCode)
		return nil
	}

	log.Printf("[PREDICTION] Memproses device %s dengan %d titik data", device.DeviceCode, len(readings))

	// Konversi data sensor ke format yang dibutuhkan Python Engine
	sensorPoints := make([]llm.SensorPoint, len(readings))
	for i, r := range readings {
		sensorPoints[i] = llm.SensorPoint{
			MQ7Value:   r.MQ7Value,
			MQ135Value: r.MQ135Value,
			PHValue:    r.PHValue,
			RecordedAt: r.RecordedAt,
		}
	}

	// Buat record prediction dengan status pending terlebih dahulu
	predictionDate := time.Now().UTC().Add(24 * time.Hour).Truncate(24 * time.Hour)
	prediction := &model.Prediction{
		DeviceID:       device.ID,
		JobID:          &jobID,
		PredictionDate: predictionDate,
		MLStatus:       model.StatusPending,
		LLMStatus:      model.StatusPending,
	}

	if err := s.predictionRepo.CreatePrediction(prediction); err != nil {
		return err
	}

	// Kirim ke Python Engine dengan timeout 60 detik (Gemini butuh lebih lama dari Anthropic)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	req := llm.PredictionRequest{
		DeviceID: device.ID.String(),
		Readings: sensorPoints,
	}

	predResp, err := s.llmClient.Predict(ctx, req)
	if err != nil {
		// Python Engine timeout atau error — tandai sebagai failed
		log.Printf("[PREDICTION] Python Engine gagal untuk device %s: %v", device.DeviceCode, err)
		prediction.MLStatus = model.StatusFailed
		prediction.LLMStatus = model.StatusFailed
		s.predictionRepo.UpdatePrediction(prediction)
		return err
	}

	// Log hasil dari Python Engine untuk debugging
	log.Printf("[PREDICTION] Response dari Python Engine untuk device %s: ml=%s, llm=%s, summary_len=%d",
		device.DeviceCode, predResp.MLStatus, predResp.LLMStatus, len(predResp.Summary))

	// Update prediction dengan hasil dari Python Engine
	prediction.PredictedMQ7 = &predResp.PredictedMQ7
	prediction.PredictedMQ135 = &predResp.PredictedMQ135
	prediction.PredictedPH = &predResp.PredictedPH
	prediction.ConfidenceScore = &predResp.ConfidenceScore
	prediction.MLModelUsed = "RandomForest"
	prediction.MLStatus = predResp.MLStatus
	prediction.LLMStatus = predResp.LLMStatus

	if err := s.predictionRepo.UpdatePrediction(prediction); err != nil {
		return err
	}

	// Simpan summary jika ada teks yang bermakna (bukan kosong dan bukan fallback placeholder)
	summaryText := predResp.Summary
	isFallback := summaryText == "" || summaryText == "Ringkasan tidak tersedia saat ini"

	if !isFallback {
		summary := &model.PredictionSummary{
			PredictionID: prediction.ID,
			Summary:      summaryText,
		}
		if err := s.predictionRepo.CreateSummary(summary); err != nil {
			log.Printf("[PREDICTION] Gagal menyimpan summary untuk device %s: %v", device.DeviceCode, err)
		} else {
			log.Printf("[PREDICTION] Summary berhasil disimpan untuk device %s (%d karakter)",
				device.DeviceCode, len(summaryText))
		}
	} else {
		log.Printf("[PREDICTION] Summary tidak disimpan untuk device %s — llm_status=%s (summary kosong atau fallback)",
			device.DeviceCode, predResp.LLMStatus)
	}

	return nil
}
