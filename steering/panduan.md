# Panduan BioSync V4

Panduan lengkap setup dari nol sampai jalan. Semua ada di sini.

---

## Cara Kerja Sistem

```
ESP32 (sensor fisik / simulator Wokwi)
   │
   │  kirim data tiap 5 menit via MQTT
   ▼
HiveMQ Cloud (broker MQTT)
   │
   ▼
Go Backend :8080  →  simpan ke PostgreSQL
   │
   └→  Python Engine :8000
            ├─ Random Forest  →  prediksi nilai sensor besok
            └─ Gemini / OpenAI  →  bikin narasi kondisi lingkungan
   │
   └→  REST API  →  Frontend React :3000
```

---

## Yang Harus Ada di Komputer

| Software | Versi | Cek dengan |
|---|---|---|
| Go | 1.22+ | `go version` |
| Node.js | 18+ | `node -v` |
| Python | 3.11+ | `python --version` |
| Docker Desktop | bebas | `docker --version` |

---

## Struktur Folder

```
BioSync_V4/
├── backend/           → Go API server
│   ├── .env           → ⚠️ config sensitif (jangan commit ke Git)
│   ├── cmd/server/    → entry point server
│   └── cmd/seeder/    → bikin akun & device awal
│
├── python-engine/     → FastAPI ML & LLM
│   ├── .env           → ⚠️ config sensitif (jangan commit ke Git)
│   ├── train.py       → script training model ML
│   └── trained_models/→ file model .pkl hasil training
│
├── frontend/          → dashboard React
└── wokwi/             → kode ESP32 untuk simulator
    └── sketch.ino
```

---

## Konfigurasi

Ada dua file `.env` yang perlu diisi. **Jangan commit file ini ke Git.**

---

### `backend/.env`

```env
APP_ENV=development
APP_PORT=8080

# ── Database PostgreSQL ─────────────────────────────────────────
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=          # ← password PostgreSQL kamu (default: kosong atau 1234)
DB_NAME=biosync_db
DB_SSLMODE=disable

# ── JWT ─────────────────────────────────────────────────────────
# ⚠️ WAJIB diganti — jangan pakai nilai default di production
# Generate dengan: python -c "import secrets; print(secrets.token_hex(32))"
JWT_SECRET=           # ← string acak minimal 32 karakter
JWT_EXPIRED_HOURS=24

# ── MQTT Broker (HiveMQ Cloud) ───────────────────────────────────
# Dapat di: https://console.hivemq.cloud → buat cluster Serverless (gratis)
# Format: tls://xxxxxxxx.s1.eu.hivemq.cloud:8883
MQTT_BROKER=          # ← hostname cluster HiveMQ kamu
MQTT_CLIENT_ID=biosync-backend
MQTT_USERNAME=        # ← dari tab Access Management di HiveMQ
MQTT_PASSWORD=        # ← dari tab Access Management di HiveMQ

# ── Python Engine ───────────────────────────────────────────────
PYTHON_ENGINE_URL=http://localhost:8000
PYTHON_ENGINE_TIMEOUT=60

# ── Scheduler ───────────────────────────────────────────────────
CRON_DEV_MODE=true    # true = tiap 5 menit, false = tiap tengah malam
```

#### Cara generate JWT Secret

```bash
python -c "import secrets; print(secrets.token_hex(32))"
```

#### Cara dapat MQTT Broker (HiveMQ Cloud)

1. Buka [console.hivemq.cloud](https://console.hivemq.cloud) → daftar/login
2. Buat cluster → pilih **Serverless** (gratis)
3. Copy **Cluster URL** — bentuknya `xxxxxxxx.s1.eu.hivemq.cloud`
4. Masuk ke **Access Management** → buat username & password
5. Isi ke `.env` dengan format `tls://xxxxxxxx.s1.eu.hivemq.cloud:8883`

---

### `python-engine/.env`

```env
APP_PORT=8000

# ── LLM Provider ────────────────────────────────────────────────
# Sistem otomatis pakai provider yang key-nya valid (Gemini dulu, lalu OpenAI)

# PILIHAN A: Google AI Studio (Gemini) — GRATIS
# Cara dapat: https://aistudio.google.com/app/apikey → Create API key
# Format key: AIzaSy-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
# ⚠️ Key yang dimulai AQ.xxx SALAH — itu Vertex AI bukan AI Studio
GEMINI_API_KEY=       # ← isi dengan key dari AI Studio (dimulai AIzaSy...)
GEMINI_MODEL=gemini-1.5-flash

# PILIHAN B: OpenAI — berbayar tapi murah (gpt-4o-mini ~$0.00015/1K token)
# Cara dapat: https://platform.openai.com/api-keys → Create new secret key
# Format key: sk-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
OPENAI_API_KEY=       # ← isi dengan key dari OpenAI (dimulai sk-...)
OPENAI_MODEL=gpt-4o-mini

# ── Model ML ────────────────────────────────────────────────────
MODEL_DIR=trained_models
```

> Kalau dua-duanya kosong, narasi AI tidak akan dibuat — prediksi angka tetap jalan normal.

---

## Setup Database

### 1. Jalankan PostgreSQL

```bash
cd backend
docker-compose up -d
```

Cek container berjalan:
```bash
docker ps
# harus ada biosync_postgres dengan status "Up"
```

### 2. Isi Data Awal (Seeder)

Jalanin cuma sekali — bikin akun admin, user, dan dua device contoh:

```bash
cd backend
go run cmd/seeder/main.go
```

Output kalau berhasil:
```
[SEEDER] Akun admin berhasil dibuat: admin@biosync.com
[SEEDER] User dummy berhasil dibuat: user@biosync.com
[SEEDER] Device berhasil dibuat: ESP32-001
[SEEDER] Device berhasil dibuat: ESP32-002
```

### 3. Catat UUID Device

UUID ini dipakai di sketch Wokwi nanti:

```bash
docker exec -it biosync_postgres psql -U postgres -d biosync_db \
  -c "SELECT id, device_code FROM devices;"
```

---

## Jalankan Backend

```bash
cd backend
go run cmd/server/main.go
```

Berhasil kalau muncul:
```
[MAIN] Migrasi database berhasil
[MAIN] Server BioSync berjalan di http://localhost:8080
[MAIN] MQTT subscriber berhasil dimulai
[CRON] Scheduler berhasil dimulai
```

Verifikasi: buka `http://localhost:8080/api/v1/health`

---

## Jalankan Python Engine

### Install

```bash
cd python-engine

python -m venv venv

# aktifin venv
venv\Scripts\activate.bat      # Windows CMD
venv\Scripts\Activate.ps1      # Windows PowerShell
source venv/bin/activate        # Mac / Linux

pip install -r requirements.txt
```

### Jalankan

```bash
uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload
```

Verifikasi: buka `http://localhost:8000/health`

### Test LLM

Setelah isi API key, test di browser:
```
http://localhost:8000/test-llm
```

Kalau berhasil muncul `"status": "ok"` dengan preview ringkasan.

---

## Training Model ML

Tanpa training, prediksi cuma pakai rata-rata bergerak (confidence 50%). Dengan training Random Forest bisa naik ke 80-90%.

### Opsi A — Data Simulasi (tidak perlu DB)

```bash
cd python-engine
python train.py --simulate
```

### Opsi B — Data Real dari DB

```bash
# semua device
python train.py

# satu device spesifik
python train.py --device UUID-DEVICE-KAMU
```

Setelah training, restart Python Engine biar model ke-load.

### Jadwal Re-training

| Kapan | Perintah |
|---|---|
| Pertama kali setup | `python train.py --simulate` |
| Setelah 1 minggu data real | `python train.py` |
| Tiap bulan | `python train.py` |
| Tambah device baru | `python train.py --device <uuid>` |

---

## Jalankan Frontend

```bash
cd frontend
npm install    # sekali saja
npm run dev
```

Buka browser: `http://localhost:3000`

---

## Testing Pakai Wokwi (Simulator ESP32)

### 1. Update Device ID

Buka `wokwi/sketch.ino`, cari dan ganti:
```cpp
const char* DEVICE_ID = "00000000-0000-0000-0000-000000000001";
// ↑ ganti sama UUID device dari database
```

### 2. Pilih Broker MQTT

**Pakai HiveMQ Cloud (sama dengan backend):**
```cpp
#define MQTT_USE_TLS 1
const char* MQTT_HOST     = "xxxxxxxx.s1.eu.hivemq.cloud";
const int   MQTT_PORT     = 8883;
const char* MQTT_USER     = "username_kamu";
const char* MQTT_PASSWORD = "password_kamu";
```

**Atau broker publik (lebih gampang untuk testing):**
```cpp
#define MQTT_USE_TLS 0
const char* MQTT_HOST = "broker.hivemq.com";
const int   MQTT_PORT = 1883;
```
Kalau pakai ini, update juga `backend/.env`:
```env
MQTT_BROKER=tcp://broker.hivemq.com:1883
MQTT_USERNAME=
MQTT_PASSWORD=
```

### 3. Jalankan di Wokwi

1. Buka [wokwi.com/projects/new/esp32](https://wokwi.com/projects/new/esp32)
2. Paste isi `sketch.ino`
3. Klik ikon puzzle → tambah `PubSubClient` dan `ArduinoJson`
4. Klik **Start Simulation**
5. Putar potentiometer untuk simulasi nilai sensor

---

## Urutan Jalanin Setiap Development

Buka 4 terminal:

```
Terminal 1 — Database
cd backend
docker-compose up -d

Terminal 2 — Go Backend
cd backend
go run cmd/server/main.go

Terminal 3 — Python Engine
cd python-engine
venv\Scripts\activate
uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload

Terminal 4 — Frontend
cd frontend
npm run dev
```

### Fresh Install dari Nol

```bash
# 1. jalanin database
cd backend && docker-compose up -d

# 2. isi data awal (sekali saja)
go run cmd/seeder/main.go

# 3. jalanin backend
go run cmd/server/main.go

# 4. setup python
cd ../python-engine
pip install -r requirements.txt

# 5. training model (pertama kali)
python train.py --simulate

# 6. jalanin python engine
uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload

# 7. jalanin frontend
cd ../frontend && npm install && npm run dev
```

---

## Troubleshooting

### Error 500 di semua endpoint

PostgreSQL tidak jalan:
```bash
cd backend
docker-compose up -d
docker ps
```

### `python_engine: "down"` di health check

Python Engine belum jalan:
```bash
cd python-engine
venv\Scripts\activate
uvicorn app.main:app --host 0.0.0.0 --port 8000 --reload
```

### Frontend: "Gagal memuat data perangkat"

Backend tidak jalan — cek terminal backend ada error tidak.

### "Model ML tidak tersedia, menggunakan prediksi rata-rata"

Model belum ditraining:
```bash
cd python-engine
python train.py --simulate
# restart Python Engine setelah selesai
```

### Narasi AI selalu "Ringkasan tidak tersedia"

Kemungkinan penyebab:

| Penyebab | Cek di |
|---|---|
| API key belum diisi | `python-engine/.env` → `GEMINI_API_KEY` atau `OPENAI_API_KEY` |
| API key format salah | Key Gemini harus dimulai `AIzaSy...`, OpenAI harus `sk-...` |
| Quota habis (429) | Tunggu beberapa menit atau ganti ke OpenAI |
| Billing belum aktif | [console.cloud.google.com/billing](https://console.cloud.google.com/billing) |

Test LLM langsung: `http://localhost:8000/test-llm`

Setelah API key beres, bersihkan data lama dan trigger ulang:
```bash
# Hapus ringkasan lama yang isinya fallback (login admin dulu)
curl -X DELETE http://localhost:8080/api/v1/admin/predictions/clear-fallback \
  -H "Authorization: Bearer TOKEN_ADMIN"

# Trigger batch prediction ulang
curl -X POST http://localhost:8080/api/v1/admin/predictions/trigger \
  -H "Authorization: Bearer TOKEN_ADMIN"
```

### Backend tidak nerima data dari Wokwi

- `DEVICE_ID` di sketch harus sama persis dengan UUID di database
- Backend dan Wokwi harus pakai broker MQTT yang **sama**
- Cek log backend — harus ada `[MAIN] MQTT subscriber berhasil dimulai`

### Seeder error "email already exists"

Seeder sudah pernah jalan. Tidak perlu jalan lagi. Kalau mau reset total:
```bash
# ⚠️ ini hapus SEMUA data di DB
docker-compose down -v
docker-compose up -d
go run cmd/seeder/main.go
```

### Port sudah dipakai

```bash
# cari proses di port tertentu
netstat -ano | findstr :8080

# kill proses (ganti 1234 dengan PID yang muncul)
taskkill /PID 1234 /F
```

---

## Akun Default (setelah seeder)

| Role | Email | Password |
|------|-------|---|
| Admin | admin@biosync.com | admin123 |
| User | user@biosync.com | user123 |

Login admin membuka panel **Diagnostik Alat** di dashboard.

---

## Ringkasan Port

| Layanan | Port | URL |
|---|---|---|
| Go Backend | 8080 | http://localhost:8080/api/v1/health |
| Python Engine | 8000 | http://localhost:8000/health |
| Frontend | 3000 | http://localhost:3000 |
| PostgreSQL | 5432 | — |

---

## Endpoint Debug Python Engine

| URL | Fungsi |
|---|---|
| `http://localhost:8000/health` | Cek server jalan |
| `http://localhost:8000/test-llm` | Test LLM — tampilkan error detail |
| `http://localhost:8000/list-models` | Lihat model Gemini yang tersedia |
