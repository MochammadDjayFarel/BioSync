# Struktur Folder BioSync

## Root

BIOSYNC_V4/
├── backend/
├── python-engine/
└── .kiro/
    └── steering/
        ├── product.md
        ├── structure.md
        ├── tech-stack.md
        └── decisions.md

## Backend (Go)

backend/
├── cmd/
│   ├── server/
│   │   └── main.go
│   └── seeder/
│       └── main.go
│
├── internal/
│   ├── handler/
│   │   ├── device.go
│   │   ├── sensor.go
│   │   ├── prediction.go
│   │   ├── alert.go
│   │   └── user.go
│   │
│   ├── service/
│   │   ├── ingestion.go
│   │   ├── prediction.go
│   │   └── scheduler.go
│   │
│   ├── repository/
│   │   ├── device.go
│   │   ├── sensor_reading.go
│   │   ├── prediction.go
│   │   ├── alert.go
│   │   └── user.go
│   │
│   ├── model/
│   │   └── types.go
│   │
│   ├── mqtt/
│   │   └── subscriber.go
│   │
│   ├── scheduler/
│   │   └── cron.go
│   │
│   └── middleware/
│       ├── auth.go
│       ├── cors.go
│       └── ratelimit.go
│
├── pkg/
│   ├── validator/
│   ├── llm/
│   └── response/
│
├── migrations/
│   └── 001_init.sql
│
├── config/
│   └── config.go
│
├── docker-compose.yml
├── .env
└── go.mod

## Python Engine

python-engine/
├── app/
│   ├── main.py
│   ├── routes/
│   │   └── predict.py
│   │
│   ├── services/
│   │   ├── ml_predict.py
│   │   └── llm_summarize.py
│   │
│   ├── models/
│   │   └── schemas.py
│   │
│   └── utils/
│       └── preprocessing.py
│
├── trained_models/
├── requirements.txt
├── .env
└── Dockerfile

## Keterangan Folder

### Backend
- cmd/server: Entry point utama, menjalankan Fiber, MQTT subscriber, dan Cron sekaligus
- cmd/seeder: Dijalankan sekali untuk mengisi data dummy dan akun admin
- internal/handler: Menerima dan memproses HTTP request dari frontend
- internal/service: Business logic utama, tidak boleh ada query DB langsung di sini
- internal/repository: Semua query ke PostgreSQL, satu-satunya layer yang boleh akses DB
- internal/model: Definisi struct semua entitas data
- internal/mqtt: Logic subscribe ke MQTT broker dan meneruskan data ke service
- internal/scheduler: Konfigurasi cron job batch prediction jam 00.00
- internal/middleware: Auth JWT, CORS, dan rate limiter
- pkg/validator: Validasi range wajar tiap sensor
- pkg/llm: Client untuk memanggil LLM API
- pkg/response: Format response JSON yang seragam untuk semua endpoint
- migrations: File SQL untuk schema database
- config: Load semua konfigurasi dari file .env

### Python Engine
- app/main.py: Entry point FastAPI
- app/routes: Endpoint HTTP yang dipanggil oleh Go
- app/services: Logic ML Random Forest dan pemanggilan LLM
- app/models: Schema Pydantic untuk validasi request dan response
- app/utils: Preprocessing dan normalisasi data sebelum masuk ML
- trained_models: Menyimpan file model yang sudah dilatih (.pkl)