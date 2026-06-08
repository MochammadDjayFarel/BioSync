// types.go - Mendefinisikan semua struct model/entitas data yang digunakan di seluruh aplikasi

package model

import (
	"time"

	"github.com/google/uuid"
)

// User - Struct yang merepresentasikan pengguna aplikasi BioSync
type User struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name      string     `gorm:"type:varchar(100);not null" json:"name"`
	Email     string     `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password  string     `gorm:"type:varchar(255);not null" json:"-"` // Tidak pernah dikembalikan ke client
	Role      string     `gorm:"type:varchar(20);not null;default:'user'" json:"role"`
	IsActive  bool       `gorm:"not null;default:true" json:"is_active"`
	CreatedAt time.Time  `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time  `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

// Device - Struct yang merepresentasikan perangkat ESP32
type Device struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	DeviceCode string     `gorm:"type:varchar(50);uniqueIndex;not null" json:"device_code"`
	Name       string     `gorm:"type:varchar(100);not null" json:"name"`
	Location   string     `gorm:"type:varchar(200)" json:"location"`
	IsActive   bool       `gorm:"not null;default:true" json:"is_active"`
	UserID     *uuid.UUID `gorm:"type:uuid" json:"user_id"`
	User       *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	CreatedAt  time.Time  `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

// APIKey - Struct yang merepresentasikan API key untuk autentikasi ESP32
type APIKey struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	DeviceID  uuid.UUID `gorm:"type:uuid;not null" json:"device_id"`
	Device    *Device   `gorm:"foreignKey:DeviceID" json:"device,omitempty"`
	KeyHash   string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"-"` // Hash tidak dikembalikan ke client
	KeyPrefix string    `gorm:"type:varchar(20);not null" json:"key_prefix"`
	IsActive  bool      `gorm:"not null;default:true" json:"is_active"`
	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
}

// SensorReading - Struct yang merepresentasikan satu baris data sensor dari ESP32
type SensorReading struct {
	ID          int64     `gorm:"primaryKey;autoIncrement" json:"id"`
	DeviceID    uuid.UUID `gorm:"type:uuid;not null" json:"device_id"`
	Device      *Device   `gorm:"foreignKey:DeviceID" json:"device,omitempty"`
	MQ7Value    float64   `gorm:"not null" json:"mq7_value"`
	MQ135Value  float64   `gorm:"not null" json:"mq135_value"`
	PHValue     float64   `gorm:"not null" json:"ph_value"`
	RecordedAt  time.Time `gorm:"not null" json:"recorded_at"`
	CreatedAt   time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
}

// PredictionJob - Struct yang merepresentasikan satu sesi batch prediction
type PredictionJob struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	ScheduledAt  time.Time  `gorm:"not null" json:"scheduled_at"`
	StartedAt    *time.Time `json:"started_at"`
	FinishedAt   *time.Time `json:"finished_at"`
	Status       string     `gorm:"type:varchar(20);not null;default:'pending'" json:"status"` // pending, running, done, failed
	TotalDevices int        `gorm:"not null;default:0" json:"total_devices"`
	Processed    int        `gorm:"not null;default:0" json:"processed"`
	ErrorLog     *string    `gorm:"type:text" json:"error_log"`
	CreatedAt    time.Time  `gorm:"not null;autoCreateTime" json:"created_at"`
}

// Prediction - Struct yang merepresentasikan hasil prediksi ML per device
type Prediction struct {
	ID              uuid.UUID          `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	DeviceID        uuid.UUID          `gorm:"type:uuid;not null" json:"device_id"`
	Device          *Device            `gorm:"foreignKey:DeviceID" json:"device,omitempty"`
	JobID           *uuid.UUID         `gorm:"type:uuid" json:"job_id"`
	PredictionDate  time.Time          `gorm:"type:date;not null" json:"prediction_date"`
	PredictedMQ7    *float64           `json:"predicted_mq7"`
	PredictedMQ135  *float64           `json:"predicted_mq135"`
	PredictedPH     *float64           `json:"predicted_ph"`
	ConfidenceScore *float64           `json:"confidence_score"`
	MLModelUsed     string             `gorm:"type:varchar(50)" json:"ml_model_used"`
	MLStatus        string             `gorm:"type:varchar(20);not null;default:'pending'" json:"ml_status"`   // pending, done, failed
	LLMStatus       string             `gorm:"type:varchar(20);not null;default:'pending'" json:"llm_status"`  // pending, done, failed
	Summary         *PredictionSummary `gorm:"foreignKey:PredictionID" json:"summary,omitempty"`
	CreatedAt       time.Time          `gorm:"not null;autoCreateTime" json:"created_at"`
}

// PredictionSummary - Struct yang merepresentasikan narasi LLM dari hasil prediksi
type PredictionSummary struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	PredictionID uuid.UUID `gorm:"type:uuid;not null;uniqueIndex" json:"prediction_id"`
	Summary      string    `gorm:"type:text;not null" json:"summary"`
	CreatedAt    time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
}

// Alert - Struct yang merepresentasikan peringatan sensor di luar batas aman
type Alert struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	DeviceID    uuid.UUID  `gorm:"type:uuid;not null" json:"device_id"`
	Device      *Device    `gorm:"foreignKey:DeviceID" json:"device,omitempty"`
	SensorType  string     `gorm:"type:varchar(20);not null" json:"sensor_type"` // mq7, mq135, ph
	Value       float64    `gorm:"not null" json:"value"`
	Threshold   float64    `gorm:"not null" json:"threshold"`
	Severity    string     `gorm:"type:varchar(20);not null;default:'warning'" json:"severity"` // warning, critical
	ResolvedAt  *time.Time `json:"resolved_at"`
	CreatedAt   time.Time  `gorm:"not null;autoCreateTime" json:"created_at"`
}

// ============================================================
// Konstanta validasi range sensor
// ============================================================

const (
	// MQ7MinValue - Nilai minimum sensor MQ-7 (CO) dalam ppm
	MQ7MinValue = 1.0
	// MQ7MaxValue - Nilai maksimum sensor MQ-7 (CO) dalam ppm
	MQ7MaxValue = 1000.0

	// MQ135MinValue - Nilai minimum sensor MQ-135 (kualitas udara) dalam ppm
	MQ135MinValue = 10.0
	// MQ135MaxValue - Nilai maksimum sensor MQ-135 (kualitas udara) dalam ppm
	MQ135MaxValue = 1000.0

	// PHMinValue - Nilai minimum sensor pH
	PHMinValue = 0.0
	// PHMaxValue - Nilai maksimum sensor pH
	PHMaxValue = 14.0

	// RoleAdmin - Konstanta role admin
	RoleAdmin = "admin"
	// RoleUser - Konstanta role user biasa
	RoleUser = "user"

	// StatusPending - Status pekerjaan/prediksi masih menunggu
	StatusPending = "pending"
	// StatusRunning - Status pekerjaan sedang berjalan
	StatusRunning = "running"
	// StatusDone - Status pekerjaan selesai berhasil
	StatusDone = "done"
	// StatusFailed - Status pekerjaan gagal
	StatusFailed = "failed"

	// SeverityWarning - Tingkat keparahan peringatan: warning
	SeverityWarning = "warning"
	// SeverityCritical - Tingkat keparahan peringatan: critical
	SeverityCritical = "critical"

	// SensorMQ7 - Nama sensor MQ-7
	SensorMQ7 = "mq7"
	// SensorMQ135 - Nama sensor MQ-135
	SensorMQ135 = "mq135"
	// SensorPH - Nama sensor pH
	SensorPH = "ph"
)
