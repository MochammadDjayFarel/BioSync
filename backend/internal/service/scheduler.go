// scheduler.go - Service yang mengelola konfigurasi dan pengelolaan cron job batch prediction

package service

import (
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// SchedulerService - Struct yang mengelola cron job untuk batch prediction
type SchedulerService struct {
	cronRunner        *cron.Cron
	predictionService *PredictionService
	devMode           bool
}

// NewSchedulerService - Membuat instance baru SchedulerService
// Parameter predictionService: Service yang berisi logic batch prediction
// Parameter devMode: Jika true, cron berjalan setiap 5 menit (development mode)
// Return: pointer ke SchedulerService
func NewSchedulerService(predictionService *PredictionService, devMode bool) *SchedulerService {
	return &SchedulerService{
		// Gunakan cron dengan timezone UTC
		cronRunner:        cron.New(cron.WithLocation(time.UTC)),
		predictionService: predictionService,
		devMode:           devMode,
	}
}

// Start - Memulai cron scheduler dengan jadwal yang sesuai mode
// Di development mode: berjalan setiap 5 menit
// Di production mode: berjalan tepat jam 00.00 UTC setiap hari
// Return: error jika gagal menambahkan job
func (s *SchedulerService) Start() error {
	// Tentukan jadwal berdasarkan mode
	var schedule string
	if s.devMode {
		// Setiap 5 menit untuk keperluan development dan pengujian
		schedule = "*/5 * * * *"
		log.Println("[SCHEDULER] Berjalan dalam mode development: setiap 5 menit")
	} else {
		// Tepat jam 00.00 UTC setiap hari untuk production
		schedule = "0 0 * * *"
		log.Println("[SCHEDULER] Berjalan dalam mode production: jam 00.00 UTC setiap hari")
	}

	// Daftarkan job batch prediction ke cron
	_, err := s.cronRunner.AddFunc(schedule, func() {
		log.Println("[SCHEDULER] Memulai batch prediction otomatis...")
		jobID, err := s.predictionService.RunBatchPrediction()
		if err != nil {
			log.Printf("[SCHEDULER] Batch prediction gagal: %v", err)
			return
		}
		log.Printf("[SCHEDULER] Batch prediction selesai, job ID: %s", jobID)
	})

	if err != nil {
		return err
	}

	// Mulai cron runner
	s.cronRunner.Start()
	log.Println("[SCHEDULER] Cron scheduler berhasil dimulai")

	return nil
}

// Stop - Menghentikan cron scheduler dengan graceful shutdown
func (s *SchedulerService) Stop() {
	if s.cronRunner != nil {
		ctx := s.cronRunner.Stop()
		// Tunggu semua job yang sedang berjalan selesai
		<-ctx.Done()
		log.Println("[SCHEDULER] Cron scheduler berhasil dihentikan")
	}
}
