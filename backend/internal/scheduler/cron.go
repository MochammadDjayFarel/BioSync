// cron.go - Konfigurasi dan inisialisasi cron job untuk batch prediction otomatis

package scheduler

import (
	"biosync/backend/internal/service"
	"log"
)

// CronScheduler - Struct pembungkus untuk konfigurasi cron job BioSync
type CronScheduler struct {
	schedulerService *service.SchedulerService
}

// NewCronScheduler - Membuat instance baru CronScheduler
// Parameter predictionService: Service batch prediction yang akan dijadwalkan
// Parameter devMode: Jika true, cron berjalan setiap 5 menit
// Return: pointer ke CronScheduler
func NewCronScheduler(predictionService *service.PredictionService, devMode bool) *CronScheduler {
	schedulerSvc := service.NewSchedulerService(predictionService, devMode)
	return &CronScheduler{
		schedulerService: schedulerSvc,
	}
}

// Start - Memulai cron scheduler
// Return: error jika gagal memulai
func (c *CronScheduler) Start() error {
	if err := c.schedulerService.Start(); err != nil {
		log.Printf("[CRON] Gagal memulai scheduler: %v", err)
		return err
	}
	log.Println("[CRON] Scheduler berhasil dimulai")
	return nil
}

// Stop - Menghentikan cron scheduler secara graceful
func (c *CronScheduler) Stop() {
	c.schedulerService.Stop()
	log.Println("[CRON] Scheduler berhasil dihentikan")
}
