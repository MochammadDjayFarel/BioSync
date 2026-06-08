// prediction.go - Repository untuk semua operasi database pada tabel predictions, prediction_jobs, dan prediction_summaries

package repository

import (
	"biosync/backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PredictionRepository - Struct yang mengelola semua query database untuk entitas Prediction dan PredictionJob
type PredictionRepository struct {
	db *gorm.DB
}

// NewPredictionRepository - Membuat instance baru PredictionRepository
// Parameter db: Koneksi database GORM
// Return: pointer ke PredictionRepository
func NewPredictionRepository(db *gorm.DB) *PredictionRepository {
	return &PredictionRepository{db: db}
}

// GetByDevice - Mengambil semua prediksi untuk device tertentu dengan pagination
// Parameter deviceID: UUID device yang dicari
// Parameter page: Nomor halaman
// Parameter limit: Jumlah data per halaman
// Return: slice Prediction, total data, dan error jika terjadi kesalahan
func (r *PredictionRepository) GetByDevice(deviceID uuid.UUID, page, limit int) ([]model.Prediction, int64, error) {
	var predictions []model.Prediction
	var total int64

	query := r.db.Model(&model.Prediction{}).Where("device_id = ?", deviceID).Preload("Summary")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Order("prediction_date DESC").Find(&predictions).Error; err != nil {
		return nil, 0, err
	}

	return predictions, total, nil
}

// GetLatestByDevice - Mengambil prediksi terbaru untuk device tertentu
// Parameter deviceID: UUID device yang dicari
// Return: data Prediction terbaru dan error jika terjadi kesalahan
func (r *PredictionRepository) GetLatestByDevice(deviceID uuid.UUID) (model.Prediction, error) {
	var prediction model.Prediction
	if err := r.db.Where("device_id = ?", deviceID).
		Preload("Summary").
		Order("prediction_date DESC").
		First(&prediction).Error; err != nil {
		return model.Prediction{}, err
	}
	return prediction, nil
}

// GetPredictionsWithFallbackSummary - Mengambil prediction yang summary-nya masih fallback text
// Digunakan untuk re-generate summary setelah API key diisi
// Return: slice Prediction dan error
func (r *PredictionRepository) GetPredictionsWithFallbackSummary() ([]model.Prediction, error) {
	var predictions []model.Prediction
	err := r.db.
		Joins("JOIN prediction_summaries ps ON ps.prediction_id = predictions.id").
		Where("ps.summary = ?", "Ringkasan tidak tersedia saat ini").
		Preload("Device").
		Order("predictions.created_at DESC").
		Limit(100).
		Find(&predictions).Error
	return predictions, err
}

// DeleteFallbackSummaries - Hapus semua summary yang masih fallback text
// agar bisa di-generate ulang oleh batch prediction berikutnya
// Return: jumlah baris yang dihapus dan error
func (r *PredictionRepository) DeleteFallbackSummaries() (int64, error) {
	result := r.db.Where("summary = ?", "Ringkasan tidak tersedia saat ini").
		Delete(&model.PredictionSummary{})
	return result.RowsAffected, result.Error
}

// CreatePrediction - Menyimpan hasil prediksi baru ke database
// Parameter prediction: Pointer ke struct Prediction yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *PredictionRepository) CreatePrediction(prediction *model.Prediction) error {
	return r.db.Create(prediction).Error
}

// UpdatePrediction - Memperbarui data prediksi di database
// Parameter prediction: Pointer ke struct Prediction dengan data yang sudah diperbarui
// Return: error jika terjadi kesalahan
func (r *PredictionRepository) UpdatePrediction(prediction *model.Prediction) error {
	return r.db.Save(prediction).Error
}

// CreateSummary - Menyimpan atau memperbarui narasi LLM dari hasil prediksi
// Menggunakan UPSERT untuk menghindari duplicate key error jika summary sudah ada
// Parameter summary: Pointer ke struct PredictionSummary yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *PredictionRepository) CreateSummary(summary *model.PredictionSummary) error {
	// Cek apakah summary untuk prediction ini sudah ada
	var existing model.PredictionSummary
	err := r.db.Where("prediction_id = ?", summary.PredictionID).First(&existing).Error
	if err == nil {
		// Sudah ada — update teks summary-nya
		return r.db.Model(&existing).Update("summary", summary.Summary).Error
	}
	// Belum ada — buat baru
	return r.db.Create(summary).Error
}

// CreateJob - Membuat record prediction job baru
// Parameter job: Pointer ke struct PredictionJob yang akan disimpan
// Return: error jika terjadi kesalahan
func (r *PredictionRepository) CreateJob(job *model.PredictionJob) error {
	return r.db.Create(job).Error
}

// UpdateJob - Memperbarui status prediction job
// Parameter job: Pointer ke struct PredictionJob dengan status terbaru
// Return: error jika terjadi kesalahan
func (r *PredictionRepository) UpdateJob(job *model.PredictionJob) error {
	return r.db.Save(job).Error
}

// GetJobByID - Mengambil data prediction job berdasarkan UUID
// Parameter id: UUID job yang dicari
// Return: data PredictionJob dan error jika terjadi kesalahan
func (r *PredictionRepository) GetJobByID(id uuid.UUID) (model.PredictionJob, error) {
	var job model.PredictionJob
	if err := r.db.First(&job, "id = ?", id).Error; err != nil {
		return model.PredictionJob{}, err
	}
	return job, nil
}

// GetAllJobs - Mengambil semua prediction job dengan pagination
// Parameter page: Nomor halaman
// Parameter limit: Jumlah data per halaman
// Return: slice PredictionJob, total data, dan error jika terjadi kesalahan
func (r *PredictionRepository) GetAllJobs(page, limit int) ([]model.PredictionJob, int64, error) {
	var jobs []model.PredictionJob
	var total int64

	if err := r.db.Model(&model.PredictionJob{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if err := r.db.Offset(offset).Limit(limit).Order("scheduled_at DESC").Find(&jobs).Error; err != nil {
		return nil, 0, err
	}

	return jobs, total, nil
}
