-- migrations/001_init.sql - Skema awal database BioSync
-- Membuat semua tabel yang dibutuhkan: users, devices, api_keys,
-- sensor_readings, prediction_jobs, predictions, prediction_summaries, alerts

-- Aktifkan ekstensi UUID
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================
-- Tabel users - Menyimpan data pengguna aplikasi (admin & user)
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name        VARCHAR(100)        NOT NULL,
    email       VARCHAR(100) UNIQUE NOT NULL,
    password    VARCHAR(255)        NOT NULL, -- bcrypt hash
    role        VARCHAR(20)         NOT NULL DEFAULT 'user', -- 'admin' atau 'user'
    is_active   BOOLEAN             NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Tabel devices - Menyimpan data perangkat ESP32
-- ============================================================
CREATE TABLE IF NOT EXISTS devices (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_code VARCHAR(50) UNIQUE  NOT NULL, -- Kode unik perangkat, misal: ESP32-001
    name        VARCHAR(100)        NOT NULL,
    location    VARCHAR(200),
    is_active   BOOLEAN             NOT NULL DEFAULT true,
    user_id     UUID                REFERENCES users(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Tabel api_keys - Menyimpan API key untuk autentikasi ESP32
-- ============================================================
CREATE TABLE IF NOT EXISTS api_keys (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id   UUID         NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    key_hash    VARCHAR(255) NOT NULL UNIQUE, -- Hash dari API key
    key_prefix  VARCHAR(20)  NOT NULL,        -- Prefix untuk identifikasi (tidak sensitif)
    is_active   BOOLEAN      NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Tabel sensor_readings - Menyimpan data sensor dari ESP32
-- ============================================================
CREATE TABLE IF NOT EXISTS sensor_readings (
    id           BIGSERIAL PRIMARY KEY,
    device_id    UUID        NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    mq7_value    FLOAT       NOT NULL, -- Nilai sensor CO (ppm)
    mq135_value  FLOAT       NOT NULL, -- Nilai sensor kualitas udara (ppm)
    ph_value     FLOAT       NOT NULL, -- Nilai sensor pH
    recorded_at  TIMESTAMPTZ NOT NULL, -- Waktu perekaman dari ESP32 (UTC)
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index untuk mempercepat query berdasarkan device_id dan waktu
CREATE INDEX IF NOT EXISTS idx_sensor_readings_device_time
    ON sensor_readings(device_id, recorded_at DESC);

-- ============================================================
-- Tabel prediction_jobs - Menyimpan status batch prediction
-- ============================================================
CREATE TABLE IF NOT EXISTS prediction_jobs (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    scheduled_at   TIMESTAMPTZ  NOT NULL,
    started_at     TIMESTAMPTZ,
    finished_at    TIMESTAMPTZ,
    status         VARCHAR(20)  NOT NULL DEFAULT 'pending', -- pending, running, done, failed
    total_devices  INT          NOT NULL DEFAULT 0,
    processed      INT          NOT NULL DEFAULT 0,
    error_log      TEXT,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Tabel predictions - Menyimpan hasil prediksi per device
-- ============================================================
CREATE TABLE IF NOT EXISTS predictions (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id        UUID        NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    job_id           UUID        REFERENCES prediction_jobs(id) ON DELETE SET NULL,
    prediction_date  DATE        NOT NULL, -- Tanggal yang diprediksi
    predicted_mq7    FLOAT,               -- Prediksi nilai MQ-7
    predicted_mq135  FLOAT,               -- Prediksi nilai MQ-135
    predicted_ph     FLOAT,               -- Prediksi nilai pH
    confidence_score FLOAT,               -- Tingkat kepercayaan model
    ml_model_used    VARCHAR(50),
    ml_status        VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, done, failed
    llm_status       VARCHAR(20) NOT NULL DEFAULT 'pending', -- pending, done, failed
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index untuk query prediksi terbaru per device
CREATE INDEX IF NOT EXISTS idx_predictions_device_date
    ON predictions(device_id, prediction_date DESC);

-- ============================================================
-- Tabel prediction_summaries - Menyimpan narasi LLM per prediksi
-- ============================================================
CREATE TABLE IF NOT EXISTS prediction_summaries (
    id            UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    prediction_id UUID        NOT NULL UNIQUE REFERENCES predictions(id) ON DELETE CASCADE,
    summary       TEXT        NOT NULL, -- Narasi hasil LLM
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- Tabel alerts - Menyimpan peringatan sensor di luar batas aman
-- ============================================================
CREATE TABLE IF NOT EXISTS alerts (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_id    UUID        NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    sensor_type  VARCHAR(20) NOT NULL, -- 'mq7', 'mq135', 'ph'
    value        FLOAT       NOT NULL, -- Nilai yang memicu alert
    threshold    FLOAT       NOT NULL, -- Batas yang dilanggar
    severity     VARCHAR(20) NOT NULL DEFAULT 'warning', -- 'warning' atau 'critical'
    resolved_at  TIMESTAMPTZ,          -- NULL berarti belum di-resolve
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index untuk query alert aktif per device
CREATE INDEX IF NOT EXISTS idx_alerts_device_resolved
    ON alerts(device_id, resolved_at);
