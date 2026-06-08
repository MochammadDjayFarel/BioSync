// subscriber.go - Mengelola koneksi ke MQTT broker dan subscribe ke topic data sensor ESP32

package mqtt

import (
	"biosync/backend/internal/repository"
	"biosync/backend/internal/service"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Subscriber - Struct yang mengelola koneksi MQTT dan pemrosesan pesan masuk
type Subscriber struct {
	client           mqtt.Client
	ingestionService *service.IngestionService
	deviceRepo       *repository.DeviceRepository
}

// Config - Konfigurasi untuk membuat koneksi MQTT
type Config struct {
	Broker   string
	ClientID string
	Username string
	Password string
}

// mqttPayload - Struct internal untuk parsing payload JSON dari ESP32
type mqttPayload struct {
	DeviceID   string    `json:"device_id"`
	MQ7Value   float64   `json:"mq7_value"`
	MQ135Value float64   `json:"mq135_value"`
	PHValue    float64   `json:"ph_value"`
	RecordedAt time.Time `json:"recorded_at"`
}

// NewSubscriber - Membuat dan menginisialisasi MQTT subscriber baru
// Parameter cfg: Konfigurasi broker MQTT
// Parameter ingestionService: Service untuk memproses data sensor yang masuk
// Parameter deviceRepo: Repository untuk validasi device
// Return: pointer ke Subscriber dan error jika koneksi gagal
func NewSubscriber(cfg Config, ingestionService *service.IngestionService, deviceRepo *repository.DeviceRepository) (*Subscriber, error) {
	// Konfigurasi opsi koneksi MQTT
	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.Broker)
	opts.SetClientID(cfg.ClientID)

	// Set kredensial jika ada
	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
		opts.SetPassword(cfg.Password)
	}

	// Aktifkan TLS jika broker menggunakan skema tls:// atau ssl://
	// HiveMQ Cloud Serverless wajib pakai TLS port 8883
	brokerLower := strings.ToLower(cfg.Broker)
	if strings.HasPrefix(brokerLower, "tls://") || strings.HasPrefix(brokerLower, "ssl://") {
		tlsConfig := &tls.Config{
			// InsecureSkipVerify false = verifikasi sertifikat server (lebih aman)
			InsecureSkipVerify: false,
		}
		opts.SetTLSConfig(tlsConfig)
		log.Println("[MQTT] TLS diaktifkan untuk koneksi ke broker")
	}

	// Callback ketika koneksi berhasil
	opts.SetOnConnectHandler(func(c mqtt.Client) {
		log.Printf("[MQTT] Berhasil terhubung ke broker: %s", cfg.Broker)
		// Subscribe ulang setelah reconnect
		subscribeTopic(c, ingestionService, deviceRepo)
	})

	// Callback ketika koneksi terputus
	opts.SetConnectionLostHandler(func(c mqtt.Client, err error) {
		log.Printf("[MQTT] Koneksi terputus dari broker: %v", err)
	})

	// Aktifkan reconnect otomatis
	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(30 * time.Second)

	// Buat client MQTT
	client := mqtt.NewClient(opts)

	// Coba koneksi ke broker
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return nil, fmt.Errorf("gagal koneksi ke MQTT broker %s: %w", cfg.Broker, token.Error())
	}

	sub := &Subscriber{
		client:           client,
		ingestionService: ingestionService,
		deviceRepo:       deviceRepo,
	}

	return sub, nil
}

// subscribeTopic - Subscribe ke topic MQTT untuk menerima data semua perangkat ESP32
// Parameter client: MQTT client yang sudah terhubung
// Parameter ingestionService: Service untuk memproses data sensor
// Parameter deviceRepo: Repository untuk validasi device
func subscribeTopic(client mqtt.Client, ingestionService *service.IngestionService, deviceRepo *repository.DeviceRepository) {
	// Subscribe ke topic wildcard untuk semua device
	// Topic format: biosync/devices/{device_id}/data
	topic := "biosync/devices/+/data"

	token := client.Subscribe(topic, 1, func(c mqtt.Client, msg mqtt.Message) {
		handleMessage(msg, ingestionService)
	})

	if token.Wait() && token.Error() != nil {
		log.Printf("[MQTT] Gagal subscribe ke topic %s: %v", topic, token.Error())
		return
	}

	log.Printf("[MQTT] Berhasil subscribe ke topic: %s", topic)
}

// handleMessage - Memproses setiap pesan MQTT yang masuk dari ESP32
// Parameter msg: Pesan MQTT yang diterima
// Parameter ingestionService: Service untuk memproses data sensor
func handleMessage(msg mqtt.Message, ingestionService *service.IngestionService) {
	log.Printf("[MQTT] Pesan diterima dari topic: %s", msg.Topic())

	// Parse payload JSON dari ESP32
	var payload mqttPayload
	if err := json.Unmarshal(msg.Payload(), &payload); err != nil {
		log.Printf("[MQTT] Gagal parse payload dari topic %s: %v", msg.Topic(), err)
		return
	}

	// Validasi device_id tidak kosong
	if payload.DeviceID == "" {
		log.Printf("[MQTT] device_id kosong pada payload dari topic: %s", msg.Topic())
		return
	}

	// Kirim ke service ingestion untuk validasi dan penyimpanan
	sensorPayload := service.SensorPayload{
		DeviceID:   payload.DeviceID,
		MQ7Value:   payload.MQ7Value,
		MQ135Value: payload.MQ135Value,
		PHValue:    payload.PHValue,
		RecordedAt: payload.RecordedAt,
	}

	if err := ingestionService.ProcessSensorData(sensorPayload); err != nil {
		log.Printf("[MQTT] Gagal memproses data dari device %s: %v", payload.DeviceID, err)
	}
}

// Disconnect - Memutuskan koneksi dari MQTT broker dengan graceful
func (s *Subscriber) Disconnect() {
	if s.client != nil && s.client.IsConnected() {
		s.client.Disconnect(250) // Tunggu 250ms sebelum memutus
		log.Println("[MQTT] Koneksi ke broker berhasil diputus")
	}
}

// IsConnected - Mengecek apakah subscriber masih terhubung ke broker
// Return: true jika terhubung, false jika tidak
func (s *Subscriber) IsConnected() bool {
	return s.client != nil && s.client.IsConnected()
}
