# Tech Stack BioSync

## Backend (Go)

| Library | Fungsi |
|---|---|
| Fiber v2 | HTTP framework utama |
| GORM | ORM untuk PostgreSQL |
| gorm driver postgres | Driver PostgreSQL untuk GORM |
| golang-jwt/jwt v5 | Generate dan validasi JWT token |
| bcrypt | Hash password user |
| paho.mqtt.golang | Subscribe ke MQTT broker, terima data ESP32 |
| robfig/cron v3 | Scheduler cron job batch prediction |
| viper | Load konfigurasi dari file .env |
| google/uuid | Generate UUID untuk primary key |

## Middleware Fiber (Bawaan, Tidak Perlu Install Tambahan)

| Middleware | Fungsi |
|---|---|
| cors | Izinkan akses dari frontend |
| logger | Log setiap HTTP request |
| recover | Tangkap panic agar server tidak crash |

## Python Engine

| Library | Fungsi |
|---|---|
| FastAPI | HTTP framework, dipanggil oleh Go |
| uvicorn | Runner untuk FastAPI |
| scikit-learn | ML model Random Forest |
| pandas | Olah dan persiapkan data sebelum ML |
| anthropic | Client LLM untuk generate narasi |
| pydantic | Validasi schema request dan response |

## Database

- PostgreSQL
- Nama database: biosync_db
- Jumlah tabel: 7
- Daftar tabel: users, devices, api_keys, sensor_readings, prediction_jobs, predictions, prediction_summaries, alerts

## Infrastruktur Lokal

| Komponen | Tools |
|---|---|
| MQTT Broker | Mosquitto via Docker |
| Database | PostgreSQL via Docker Compose |

## Perangkat IoT

| Komponen | Detail |
|---|---|
| Mikrokontroler | ESP32 |
| Sensor CO | MQ-7 |
| Sensor Kualitas Udara | MQ-135 |
| Sensor pH | PH-4502C |
| Protokol | MQTT |
| Interval Kirim | Setiap 5 menit |
| MQTT Topic | biosync/devices/{device_id}/data |