// config.go - Memuat semua konfigurasi aplikasi dari file .env menggunakan Viper

package config

import (
	"log"

	"github.com/spf13/viper"
)

// Config - Struct yang menampung semua konfigurasi aplikasi
type Config struct {
	// Konfigurasi server
	AppEnv  string
	AppPort string

	// Konfigurasi database PostgreSQL
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	// Konfigurasi JWT
	JWTSecret       string
	JWTExpiredHours int

	// Konfigurasi MQTT Broker
	MQTTBroker   string
	MQTTClientID string
	MQTTUsername string
	MQTTPassword string

	// Konfigurasi Python Engine
	PythonEngineURL     string
	PythonEngineTimeout int

	// Konfigurasi Scheduler
	CronDevMode bool
}

// Load - Memuat konfigurasi dari file .env dan mengembalikan struct Config
// Return: pointer ke Config dan error jika terjadi kesalahan
func Load() (*Config, error) {
	// Set nama file konfigurasi
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	// Baca file .env
	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Peringatan: file .env tidak ditemukan, menggunakan environment variable sistem: %v", err)
	}

	// Set nilai default
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_PORT", "8080")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("JWT_EXPIRED_HOURS", 24)
	viper.SetDefault("PYTHON_ENGINE_TIMEOUT", 30)
	viper.SetDefault("CRON_DEV_MODE", false)
	viper.SetDefault("MQTT_CLIENT_ID", "biosync-backend")

	cfg := &Config{
		AppEnv:  viper.GetString("APP_ENV"),
		AppPort: viper.GetString("APP_PORT"),

		DBHost:     viper.GetString("DB_HOST"),
		DBPort:     viper.GetString("DB_PORT"),
		DBUser:     viper.GetString("DB_USER"),
		DBPassword: viper.GetString("DB_PASSWORD"),
		DBName:     viper.GetString("DB_NAME"),
		DBSSLMode:  viper.GetString("DB_SSLMODE"),

		JWTSecret:       viper.GetString("JWT_SECRET"),
		JWTExpiredHours: viper.GetInt("JWT_EXPIRED_HOURS"),

		MQTTBroker:   viper.GetString("MQTT_BROKER"),
		MQTTClientID: viper.GetString("MQTT_CLIENT_ID"),
		MQTTUsername: viper.GetString("MQTT_USERNAME"),
		MQTTPassword: viper.GetString("MQTT_PASSWORD"),

		PythonEngineURL:     viper.GetString("PYTHON_ENGINE_URL"),
		PythonEngineTimeout: viper.GetInt("PYTHON_ENGINE_TIMEOUT"),

		CronDevMode: viper.GetBool("CRON_DEV_MODE"),
	}

	return cfg, nil
}
