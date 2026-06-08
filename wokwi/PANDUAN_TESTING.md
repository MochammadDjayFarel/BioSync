# Panduan Testing BioSync dengan Wokwi

## Gambaran Umum

Wokwi adalah simulator ESP32 online. Karena Wokwi berjalan di browser,
ESP32 virtual-nya tidak bisa langsung mengakses localhost. Ada dua pilihan:

```
Pilihan A (Mudah):   Wokwi → broker.hivemq.com (publik) ← Go Backend
Pilihan B (Lokal):   Wokwi → ngrok tunnel → Mosquitto localhost ← Go Backend
```

---

## Pilihan A: Broker MQTT Publik (Paling Mudah)

Pakai `broker.hivemq.com` sebagai perantara. Tidak perlu daftar, langsung jalan.
Cocok untuk testing cepat, tapi jangan kirim data sensitif.

### 1. Update .env Backend

Buka `backend/.env`, ubah MQTT_BROKER:

```env
MQTT_BROKER=tcp://broker.hivemq.com:1883
MQTT_CLIENT_ID=biosync-backend
MQTT_USERNAME=
MQTT_PASSWORD=
```

### 2. Dapatkan UUID Device dari Seeder

Setelah menjalankan seeder, cek UUID device di database:

```sql
-- Jalankan query ini di PostgreSQL
SELECT id, device_code, name FROM devices;
```

Salin UUID salah satu device, misal: `a1b2c3d4-e5f6-7890-abcd-ef1234567890`

### 3. Update sketch.ino Wokwi

Buka `wokwi/sketch.ino`. Untuk testing cepat, pastikan:

```cpp
#define MQTT_USE_TLS 0  // Broker publik
const char* DEVICE_ID = "00000000-0000-0000-0000-000000000001"; // ESP32-001 dari seeder
```

Putar knob potentiometer di diagram Wokwi untuk mengubah nilai MQ-7, MQ-135, dan pH secara manual.

### 4. Upload ke Wokwi

1. Buka https://wokwi.com
2. Klik **New Project** → pilih **ESP32**
3. Hapus semua kode di editor, paste isi `sketch.ino`
4. Klik ikon **Libraries** (puzzle piece), tambahkan:
   - `PubSubClient`
   - `ArduinoJson`
5. Klik **Start Simulation** (tombol play)
6. Lihat Serial Monitor — data akan dikirim setiap 30 detik

### 5. Jalankan Backend

```bash
# Terminal 1: Jalankan database dan MQTT lokal (opsional kalau pakai broker publik)
docker-compose up -d

# Terminal 2: Jalankan backend
go run cmd/server/main.go

# Terminal 3: Jalankan seeder (pertama kali saja)
go run cmd/seeder/main.go
```

### 6. Verifikasi Data Masuk

Lihat log backend di terminal — harus ada log seperti ini:
```
[MQTT] Pesan diterima dari topic: biosync/devices/UUID/data
[INGESTION] Data sensor berhasil disimpan dari device UUID
```

### Pakai HiveMQ Cloud (sama dengan backend/.env production)

Jika backend sudah pakai HiveMQ Cloud TLS, ubah di `sketch.ino`:

```cpp
#define MQTT_USE_TLS 1
const char* MQTT_HOST     = "your-cluster.s1.eu.hivemq.cloud";
const int   MQTT_PORT     = 8883;
const char* MQTT_USER     = "biosync";
const char* MQTT_PASSWORD = "password-dari-env";
```

Backend dan Wokwi **harus** terhubung ke broker yang sama agar data masuk.

---

## Pilihan B: ngrok (Expose Mosquitto Lokal)

Pakai ini kalau mau tetap pakai Mosquitto lokal.

### 1. Install ngrok

Download dari https://ngrok.com/download, atau:
```bash
# Windows (Chocolatey)
choco install ngrok

# Atau download zip dari website, ekstrak, jalankan langsung
```

### 2. Expose Port Mosquitto

```bash
# Buka terminal baru, jalankan ngrok
ngrok tcp 1883
```

Output akan seperti ini:
```
Forwarding  tcp://0.tcp.ap.ngrok.io:12345 -> localhost:1883
```

Catat: `0.tcp.ap.ngrok.io` dan port `12345`

### 3. Update sketch.ino

```cpp
const char* MQTT_HOST = "0.tcp.ap.ngrok.io";  // Host ngrok kamu
const int   MQTT_PORT = 12345;                 // Port ngrok kamu
```

### 4. .env Backend tetap pakai localhost

```env
MQTT_BROKER=tcp://localhost:1883  # Tetap lokal
```

---

## Cara Testing Lengkap Step by Step

### Langkah 1: Siapkan Database

```bash
# Jalankan Docker (PostgreSQL + Mosquitto)
docker-compose up -d

# Tunggu PostgreSQL siap, lalu jalankan seeder
go run cmd/seeder/main.go
```

Output seeder:
```
[SEEDER] Akun admin berhasil dibuat: admin@biosync.com
[SEEDER] User dummy berhasil dibuat: user@biosync.com
[SEEDER] Device berhasil dibuat: Sensor Ruang A (ESP32-001)
[SEEDER] Device berhasil dibuat: Sensor Ruang B (ESP32-002)
```

### Langkah 2: Cek UUID Device

```bash
# Di terminal PostgreSQL
docker exec -it biosync_postgres psql -U postgres -d biosync_db -c "SELECT id, device_code FROM devices;"
```

Salin UUID device pertama.

### Langkah 3: Jalankan Backend

```bash
go run cmd/server/main.go
```

Harus terlihat:
```
[MAIN] Server BioSync berjalan di http://localhost:8080
[MQTT] Berhasil terhubung ke broker
[MQTT] Berhasil subscribe ke topic: biosync/devices/+/data
```

### Langkah 4: Test Login via API

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@biosync.com","password":"admin123"}'
```

Response berhasil:
```json
{
  "success": true,
  "data": {
    "token": "eyJhbGci...",
    "user": { "role": "admin" }
  },
  "message": "Login berhasil"
}
```

### Langkah 5: Jalankan Wokwi

1. Buka https://wokwi.com/projects/new/esp32
2. Paste kode `sketch.ino`
3. Update `DEVICE_ID` dengan UUID dari Langkah 2
4. Tambahkan library `PubSubClient` dan `ArduinoJson`
5. Klik Start Simulation

### Langkah 6: Verifikasi Data Tersimpan

```bash
# Ambil token dari Langkah 4, ganti TOKEN_KAMU
TOKEN="eyJhbGci..."
UUID_DEVICE="UUID-DARI-LANGKAH-2"

curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/devices/$UUID_DEVICE/readings/latest"
```

---

## Troubleshooting

### ESP32 tidak bisa konek ke WiFi di Wokwi
Wokwi menggunakan SSID virtual `Wokwi-GUEST` tanpa password. Pastikan sketch pakai:
```cpp
const char* WIFI_SSID = "Wokwi-GUEST";
const char* WIFI_PASSWORD = "";
```

### Backend tidak menerima data
1. Pastikan `DEVICE_ID` di sketch sama persis dengan UUID device di database
2. Cek MQTT_BROKER di `.env` sudah diubah ke `broker.hivemq.com`
3. Pastikan backend sudah restart setelah ubah `.env`

### Data ditolak (validasi sensor gagal)
Cek Serial Monitor Wokwi, nilai sensor harus dalam range:
- MQ-7: 1 - 1000 ppm
- MQ-135: 10 - 1000 ppm  
- pH: 0 - 14

### Error "device tidak terdaftar"
UUID device di sketch tidak ada di database. Jalankan seeder dulu, lalu ambil UUID yang benar dari DB.

---

## Akun Default (setelah seeder)

| Role  | Email                  | Password  |
|-------|------------------------|-----------|
| Admin | admin@biosync.com      | admin123  |
| User  | user@biosync.com       | user123   |
