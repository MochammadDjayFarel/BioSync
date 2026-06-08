# API Specification BioSync

## Base URL
http://localhost:8080/api/v1

## Format Response
Semua response menggunakan format berikut:

Sukses single data:
{
  "success": true,
  "data": {},
  "message": "OK"
}

Sukses list data:
{
  "success": true,
  "data": [],
  "meta": {
    "total": 0,
    "page": 1,
    "limit": 20
  },
  "message": "OK"
}

Error:
{
  "success": false,
  "data": null,
  "message": "pesan error yang jelas"
}

## Header Wajib
Untuk semua endpoint yang membutuhkan autentikasi:
Authorization: Bearer {jwt_token}

Untuk endpoint ESP32:
X-API-Key: {api_key_device}

---

## AUTH

### Login
POST /api/v1/auth/login

Request Body:
{
  "email": "admin@biosync.com",
  "password": "password123"
}

Response Sukses (200):
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": "uuid",
      "name": "Admin BioSync",
      "email": "admin@biosync.com",
      "role": "admin"
    }
  },
  "message": "Login berhasil"
}

Response Error (401):
{
  "success": false,
  "data": null,
  "message": "Email atau password salah"
}

---

### Logout
POST /api/v1/auth/logout
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": null,
  "message": "Logout berhasil"
}

---

## USERS
Semua endpoint user hanya bisa diakses oleh Admin.

### Get All Users
GET /api/v1/users
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "name": "John Doe",
      "email": "john@biosync.com",
      "role": "user",
      "is_active": true,
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "total": 10,
    "page": 1,
    "limit": 20
  },
  "message": "OK"
}

---

### Create User
POST /api/v1/users
Header: Authorization: Bearer {token}

Request Body:
{
  "name": "John Doe",
  "email": "john@biosync.com",
  "password": "password123",
  "role": "user"
}

Response Sukses (201):
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "John Doe",
    "email": "john@biosync.com",
    "role": "user",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  },
  "message": "User berhasil dibuat"
}

Response Error (400):
{
  "success": false,
  "data": null,
  "message": "Email sudah digunakan"
}

---

### Update User
PUT /api/v1/users/:id
Header: Authorization: Bearer {token}

Request Body:
{
  "name": "John Doe Updated",
  "email": "john.updated@biosync.com",
  "is_active": true
}

Response Sukses (200):
{
  "success": true,
  "data": {
    "id": "uuid",
    "name": "John Doe Updated",
    "email": "john.updated@biosync.com",
    "role": "user",
    "is_active": true,
    "created_at": "2024-01-01T00:00:00Z"
  },
  "message": "User berhasil diupdate"
}

---

### Delete User
DELETE /api/v1/users/:id
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": null,
  "message": "User berhasil dihapus"
}

---

## DEVICES

### Get All Devices
GET /api/v1/devices
Header: Authorization: Bearer {token}

Catatan:
- Admin: mendapatkan semua device
- User: hanya mendapatkan device miliknya

Response Sukses (200):
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "device_code": "ESP32-001",
      "name": "Sensor Ruang A",
      "location": "Gedung A Lantai 1",
      "is_active": true,
      "user_id": "uuid",
      "user_name": "John Doe",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "total": 5,
    "page": 1,
    "limit": 20
  },
  "message": "OK"
}

---

### Get Device by ID
GET /api/v1/devices/:id
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": {
    "id": "uuid",
    "device_code": "ESP32-001",
    "name": "Sensor Ruang A",
    "location": "Gedung A Lantai 1",
    "is_active": true,
    "user_id": "uuid",
    "user_name": "John Doe",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "message": "OK"
}

Response Error (404):
{
  "success": false,
  "data": null,
  "message": "Device tidak ditemukan"
}

---

### Create Device
POST /api/v1/devices
Header: Authorization: Bearer {token}
Role: Admin only

Request Body:
{
  "device_code": "ESP32-001",
  "name": "Sensor Ruang A",
  "location": "Gedung A Lantai 1",
  "user_id": "uuid"
}

Response Sukses (201):
{
  "success": true,
  "data": {
    "id": "uuid",
    "device_code": "ESP32-001",
    "name": "Sensor Ruang A",
    "location": "Gedung A Lantai 1",
    "is_active": true,
    "user_id": "uuid",
    "api_key": "biosync_abc123xyz789",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "message": "Device berhasil dibuat"
}

Catatan: api_key hanya muncul sekali saat create, simpan baik-baik.

---

### Update Device
PUT /api/v1/devices/:id
Header: Authorization: Bearer {token}
Role: Admin only

Request Body:
{
  "name": "Sensor Ruang A Updated",
  "location": "Gedung A Lantai 2",
  "is_active": true,
  "user_id": "uuid"
}

Response Sukses (200):
{
  "success": true,
  "data": {
    "id": "uuid",
    "device_code": "ESP32-001",
    "name": "Sensor Ruang A Updated",
    "location": "Gedung A Lantai 2",
    "is_active": true,
    "user_id": "uuid",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "message": "Device berhasil diupdate"
}

---

### Delete Device
DELETE /api/v1/devices/:id
Header: Authorization: Bearer {token}
Role: Admin only

Response Sukses (200):
{
  "success": true,
  "data": null,
  "message": "Device berhasil dinonaktifkan"
}

---

## SENSOR READINGS

### Get Readings 24 Jam Terakhir
GET /api/v1/devices/:id/readings
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": [
    {
      "id": 1,
      "device_id": "uuid",
      "mq7_value": 45.23,
      "mq135_value": 120.50,
      "ph_value": 7.20,
      "recorded_at": "2024-01-01T12:00:00Z"
    }
  ],
  "meta": {
    "total": 288,
    "page": 1,
    "limit": 288
  },
  "message": "OK"
}

---

### Get Readings dengan Filter Waktu
GET /api/v1/devices/:id/readings?from=2024-01-01T00:00:00Z&to=2024-01-02T00:00:00Z
Header: Authorization: Bearer {token}

Query Params:
- from: waktu mulai (ISO 8601, UTC)
- to: waktu akhir (ISO 8601, UTC)

Response sama dengan di atas.

---

### Get Reading Terbaru
GET /api/v1/devices/:id/readings/latest
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": {
    "id": 1,
    "device_id": "uuid",
    "mq7_value": 45.23,
    "mq135_value": 120.50,
    "ph_value": 7.20,
    "recorded_at": "2024-01-01T12:00:00Z"
  },
  "message": "OK"
}

---

## PREDICTIONS

### Get Semua Prediksi Device
GET /api/v1/devices/:id/predictions
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "device_id": "uuid",
      "prediction_date": "2024-01-02",
      "predicted_mq7": 48.50,
      "predicted_mq135": 125.30,
      "predicted_ph": 7.10,
      "confidence_score": 0.85,
      "ml_model_used": "RandomForest",
      "ml_status": "done",
      "llm_status": "done",
      "summary": "Kualitas udara diprediksi dalam kondisi normal besok...",
      "created_at": "2024-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "total": 30,
    "page": 1,
    "limit": 20
  },
  "message": "OK"
}

---

### Get Prediksi Terbaru Device
GET /api/v1/devices/:id/predictions/latest
Header: Authorization: Bearer {token}

Response Sukses (200):
{
  "success": true,
  "data": {
    "id": "uuid",
    "device_id": "uuid",
    "prediction_date": "2024-01-02",
    "predicted_mq7": 48.50,
    "predicted_mq135": 125.30,
    "predicted_ph": 7.10,
    "confidence_score": 0.85,
    "ml_model_used": "RandomForest",
    "ml_status": "done",
    "llm_status": "done",
    "summary": "Kualitas udara diprediksi dalam kondisi normal besok...",
    "created_at": "2024-01-01T00:00:00Z"
  },
  "message": "OK"
}

---

### Get Status Prediction Jobs
GET /api/v1/predictions/jobs
Header: Authorization: Bearer {token}
Role: Admin only

Response Sukses (200):
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "scheduled_at": "2024-01-01T00:00:00Z",
      "started_at": "2024-01-01T00:00:01Z",
      "finished_at": "2024-01-01T00:02:30Z",
      "status": "done",
      "total_devices": 10,
      "processed": 10,
      "error_log": null
    }
  ],
  "meta": {
    "total": 30,
    "page": 1,
    "limit": 20
  },
  "message": "OK"
}

---

## ALERTS

### Get Semua Alert Aktif
GET /api/v1/alerts
Header: Authorization: Bearer {token}
Role: Admin only

Response Sukses (200):
{
  "success": true,
  "data": [
    {
      "id": "uuid",
      "device_id": "uuid",
      "device_name": "Sensor Ruang A",
      "sensor_type": "mq7",
      "value": 1050.00,
      "threshold": 1000.00,
      "severity": "critical",
      "resolved_at": null,
      "created_at": "2024-01-01T12:00:00Z"
    }
  ],
  "meta": {
    "total": 5,
    "page": 1,
    "limit": 20
  },
  "message": "OK"
}

---

### Get Alert per Device
GET /api/v1/devices/:id/alerts
Header: Authorization: Bearer {token}

Response sama dengan di atas namun hanya untuk device tersebut.

---

### Resolve Alert
PATCH /api/v1/alerts/:id/resolve
Header: Authorization: Bearer {token}
Role: Admin only

Response Sukses (200):
{
  "success": true,
  "data": {
    "id": "uuid",
    "resolved_at": "2024-01-01T13:00:00Z"
  },
  "message": "Alert berhasil di-resolve"
}

---

## ADMIN TOOLS

### Manual Trigger Prediction
POST /api/v1/admin/predictions/trigger
Header: Authorization: Bearer {token}
Role: Admin only

Catatan: Hanya tersedia di APP_ENV=development

Response Sukses (200):
{
  "success": true,
  "data": {
    "job_id": "uuid",
    "status": "running",
    "total_devices": 10
  },
  "message": "Batch prediction berhasil ditrigger"
}

Response Error (403):
{
  "success": false,
  "data": null,
  "message": "Endpoint ini hanya tersedia di mode development"
}

---

## HEALTH CHECK

### Health Check
GET /api/v1/health

Tidak perlu token, endpoint publik.

Response Sukses (200):
{
  "success": true,
  "data": {
    "server": "ok",
    "database": "ok",
    "python_engine": "ok",
    "mqtt": "ok"
  },
  "message": "OK"
}

Response Sebagian Down (200):
{
  "success": true,
  "data": {
    "server": "ok",
    "database": "ok",
    "python_engine": "down",
    "mqtt": "ok"
  },
  "message": "Sebagian layanan tidak tersedia"
}

---

## ESP32 — Kirim Data Sensor

### Publish via MQTT
Topic: biosync/devices/{device_id}/data
Header MQTT: X-API-Key: {api_key_device}

Payload JSON:
{
  "device_id": "uuid",
  "mq7_value": 45.23,
  "mq135_value": 120.50,
  "ph_value": 7.20,
  "recorded_at": "2024-01-01T12:00:00Z"
}

Catatan:
- recorded_at wajib UTC
- Kalau nilai di luar range wajar, data akan ditolak server
- MQ-7: 1 - 1000 ppm
- MQ-135: 10 - 1000 ppm
- pH: 0 - 14

---

## HTTP Status Code yang Digunakan

| Code | Keterangan |
|---|---|
| 200 | Sukses |
| 201 | Sukses membuat data baru |
| 400 | Request tidak valid |
| 401 | Tidak terautentikasi |
| 403 | Tidak punya akses |
| 404 | Data tidak ditemukan |
| 500 | Internal server error |