// sensor.go - Menyediakan fungsi validasi range nilai sensor dari ESP32

package validator

import (
	"biosync/backend/internal/model"
	"fmt"
)

// ValidationError - Struct yang merepresentasikan error validasi sensor
type ValidationError struct {
	Sensor  string  // Nama sensor yang gagal validasi
	Value   float64 // Nilai yang diterima
	Min     float64 // Nilai minimum yang diizinkan
	Max     float64 // Nilai maksimum yang diizinkan
}

// Error - Mengimplementasikan interface error untuk ValidationError
func (e *ValidationError) Error() string {
	return fmt.Sprintf("nilai sensor %s (%.2f) di luar range wajar [%.2f - %.2f]",
		e.Sensor, e.Value, e.Min, e.Max)
}

// ValidateSensorReading - Memvalidasi semua nilai sensor dari satu pembacaan ESP32
// Parameter mq7: Nilai sensor MQ-7 (CO) dalam ppm
// Parameter mq135: Nilai sensor MQ-135 (kualitas udara) dalam ppm
// Parameter ph: Nilai sensor pH
// Return: error jika ada nilai yang di luar range, nil jika semua valid
func ValidateSensorReading(mq7, mq135, ph float64) error {
	// Validasi sensor MQ-7 (CO)
	if mq7 < model.MQ7MinValue || mq7 > model.MQ7MaxValue {
		return &ValidationError{
			Sensor: model.SensorMQ7,
			Value:  mq7,
			Min:    model.MQ7MinValue,
			Max:    model.MQ7MaxValue,
		}
	}

	// Validasi sensor MQ-135 (kualitas udara)
	if mq135 < model.MQ135MinValue || mq135 > model.MQ135MaxValue {
		return &ValidationError{
			Sensor: model.SensorMQ135,
			Value:  mq135,
			Min:    model.MQ135MinValue,
			Max:    model.MQ135MaxValue,
		}
	}

	// Validasi sensor pH
	if ph < model.PHMinValue || ph > model.PHMaxValue {
		return &ValidationError{
			Sensor: model.SensorPH,
			Value:  ph,
			Min:    model.PHMinValue,
			Max:    model.PHMaxValue,
		}
	}

	return nil
}
