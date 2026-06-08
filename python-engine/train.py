"""
train.py - Script untuk melatih model Random Forest BioSync
============================================================
Jalankan script ini setelah ada data sensor di database.

Cara pakai:
    python train.py                    # latih model generik dari semua device
    python train.py --device <uuid>    # latih model spesifik untuk satu device
    python train.py --simulate         # buat data simulasi + latih (untuk testing)

Catatan:
- Butuh minimal 100 baris data sensor di DB untuk hasil yang baik
- Makin banyak data, makin akurat model
- Model disimpan ke folder trained_models/
"""

import os
import sys
import argparse
import logging
import numpy as np
import pandas as pd
import joblib
from pathlib import Path
from datetime import datetime, timedelta
from sklearn.ensemble import RandomForestRegressor
from sklearn.model_selection import train_test_split
from sklearn.metrics import mean_absolute_error, r2_score
from dotenv import load_dotenv

# Load .env
load_dotenv()

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s"
)
logger = logging.getLogger(__name__)

MODEL_DIR = Path(os.getenv("MODEL_DIR", "trained_models"))
MODEL_DIR.mkdir(exist_ok=True)


# ── Koneksi Database ───────────────────────────────────────────────────────────

def get_db_connection():
    """Buat koneksi ke PostgreSQL menggunakan psycopg2."""
    try:
        import psycopg2
        import psycopg2.extras
    except ImportError:
        logger.error("psycopg2 belum terinstall. Jalankan: pip install psycopg2-binary")
        sys.exit(1)

    conn = psycopg2.connect(
        host=os.getenv("DB_HOST", "localhost"),
        port=os.getenv("DB_PORT", "5432"),
        user=os.getenv("DB_USER", "postgres"),
        password=os.getenv("DB_PASSWORD", "1234"),
        dbname=os.getenv("DB_NAME", "biosync_db"),
    )
    return conn


def load_data_from_db(device_id: str = None) -> pd.DataFrame:
    """
    Ambil data sensor dari PostgreSQL.
    Jika device_id diberikan, ambil data device itu saja.
    Jika tidak, ambil semua data dari semua device aktif.
    """
    conn = get_db_connection()
    try:
        with conn.cursor() as cur:
            if device_id:
                query = """
                    SELECT sr.mq7_value, sr.mq135_value, sr.ph_value,
                           sr.recorded_at, sr.device_id
                    FROM sensor_readings sr
                    JOIN devices d ON d.id = sr.device_id
                    WHERE sr.device_id = %s
                      AND d.is_active = true
                    ORDER BY sr.recorded_at ASC
                """
                cur.execute(query, (device_id,))
            else:
                query = """
                    SELECT sr.mq7_value, sr.mq135_value, sr.ph_value,
                           sr.recorded_at, sr.device_id::text
                    FROM sensor_readings sr
                    JOIN devices d ON d.id = sr.device_id
                    WHERE d.is_active = true
                    ORDER BY sr.recorded_at ASC
                """
                cur.execute(query)

            rows = cur.fetchall()
            columns = ["mq7_value", "mq135_value", "ph_value", "recorded_at", "device_id"]
            df = pd.DataFrame(rows, columns=columns)

        logger.info(f"Berhasil load {len(df)} baris data dari database")
        return df

    finally:
        conn.close()


# ── Data Simulasi ─────────────────────────────────────────────────────────────

def generate_simulated_data(n_days: int = 30) -> pd.DataFrame:
    """
    Generate data simulasi realistis untuk testing training.

    Simulasi mencerminkan fenomena nyata:
    - CO dan kualitas udara berkorelasi (polusi bersama)
    - Hujan turunkan pH air (CO2 + H2O → asam karbonat)
    - Nilai berfluktuasi berdasarkan waktu hari
    - Ada noise sensor yang wajar
    """
    logger.info(f"Generating {n_days} hari data simulasi...")

    np.random.seed(42)
    now = datetime.utcnow()
    start = now - timedelta(days=n_days)

    # Buat timestamp setiap 5 menit
    timestamps = pd.date_range(start=start, end=now, freq="5min")
    n = len(timestamps)

    # Indeks waktu
    hours = np.array([t.hour for t in timestamps])
    days = np.arange(n)

    # ── Pola MQ-7 (CO) ──────────────────────────────────────────────
    # Tinggi pagi (jam 6-9, jam sibuk) dan sore (17-20)
    # Rendah malam hari
    co_base = 30 + 20 * np.sin(2 * np.pi * hours / 24 - np.pi / 3)
    # Trend mingguan (lebih tinggi hari kerja)
    co_weekly = 10 * np.sin(2 * np.pi * days / (7 * 288))
    # Noise
    co_noise = np.random.normal(0, 5, n)
    mq7 = np.clip(co_base + co_weekly + co_noise, 5, 400)

    # ── Pola MQ-135 (AQI/kualitas udara) ────────────────────────────
    # Berkorelasi dengan CO tapi dengan skala berbeda
    # Tinggi siang hari (aktivitas industri)
    aqi_base = 80 + 40 * np.sin(2 * np.pi * hours / 24 - np.pi / 4)
    # Korelasi dengan CO (polusi bersama)
    aqi_from_co = 0.5 * mq7
    aqi_noise = np.random.normal(0, 10, n)
    mq135 = np.clip(aqi_base + aqi_from_co + aqi_noise, 20, 600)

    # ── Pola pH Air ──────────────────────────────────────────────────
    # Baseline netral sekitar 7.0
    # Ketika AQI tinggi → pH turun (fenomena hujan asam)
    # Ada lag: efek polutan pada pH terjadi setelah beberapa jam
    ph_base = 7.0
    # Shift pH berdasarkan AQI (lebih banyak polutan = lebih asam)
    # Normalisasi AQI ke rentang kecil untuk pengaruh pH
    aqi_normalized = (mq135 - mq135.mean()) / mq135.std()
    ph_from_aqi = -0.3 * aqi_normalized  # korelasi negatif
    # Lag efek: gunakan nilai rata-rata mq135 beberapa periode lalu
    lag_window = 12  # 1 jam lalu
    ph_lag = np.zeros(n)
    for i in range(n):
        if i >= lag_window:
            avg_past_mq135 = mq135[i - lag_window:i].mean()
            ph_lag[i] = -0.2 * (avg_past_mq135 - mq135.mean()) / mq135.std()
    # Fluktuasi alami pH (curah hujan, sumber air)
    ph_natural = 0.3 * np.sin(2 * np.pi * days / (3 * 288))
    ph_noise = np.random.normal(0, 0.1, n)
    ph = np.clip(ph_base + ph_from_aqi + ph_lag + ph_natural + ph_noise, 4.5, 9.5)

    df = pd.DataFrame({
        "mq7_value": mq7,
        "mq135_value": mq135,
        "ph_value": ph,
        "recorded_at": timestamps,
        "device_id": "simulated-device-001",
    })

    logger.info(f"Data simulasi dibuat: {len(df)} titik data")
    logger.info(f"  MQ-7   : mean={mq7.mean():.1f}, std={mq7.std():.1f}")
    logger.info(f"  MQ-135 : mean={mq135.mean():.1f}, std={mq135.std():.1f}")
    logger.info(f"  pH     : mean={ph.mean():.2f}, std={ph.std():.2f}")
    return df


# ── Feature Engineering ───────────────────────────────────────────────────────

def build_features_and_targets(df: pd.DataFrame, horizon_steps: int = 288) -> tuple:
    """
    Buat fitur (X) dan target (y) untuk training.

    horizon_steps = 288 = 24 jam ke depan (setiap 5 menit × 288 = 24 jam)

    Fitur yang digunakan:
    - Statistik 24 jam terakhir per sensor (mean, std, min, max, median, p25, p75, trend)
    - Korelasi silang: nilai MQ-135 mempengaruhi pH (lag cross-sensor)
    - Fitur waktu: jam, hari dalam seminggu
    """
    df = df.copy()
    df["recorded_at"] = pd.to_datetime(df["recorded_at"], utc=True)
    df = df.sort_values("recorded_at").reset_index(drop=True)

    sensors = ["mq7_value", "mq135_value", "ph_value"]
    window = 288  # 24 jam data historis (fitur input)

    feature_rows = []
    target_mq7 = []
    target_mq135 = []
    target_ph = []

    for i in range(window, len(df) - horizon_steps):
        window_df = df.iloc[i - window:i]
        target_row = df.iloc[i + horizon_steps]

        row = []

        # ── Fitur statistik per sensor ──────────────────────────────
        for sensor in sensors:
            vals = window_df[sensor].values
            row.extend([
                np.mean(vals),
                np.std(vals),
                np.min(vals),
                np.max(vals),
                np.median(vals),
                np.percentile(vals, 25),
                np.percentile(vals, 75),
                # Tren: rata-rata 6 jam terakhir vs 24 jam keseluruhan
                np.mean(vals[-72:]) - np.mean(vals),
                # Rate of change: nilai terbaru vs 1 jam lalu
                vals[-1] - vals[-12] if len(vals) >= 12 else 0,
            ])

        # ── Fitur korelasi silang MQ-135 → pH (fenomena hujan asam) ─
        # Rata-rata MQ-135 2 jam terakhir sebagai predictor pH
        mq135_recent = window_df["mq135_value"].tail(24).mean()
        # Rata-rata MQ-135 8 jam terakhir (lag lebih panjang)
        mq135_lagged = window_df["mq135_value"].tail(96).mean()
        # Korelasi CO dengan kualitas udara
        co_aqi_corr = np.corrcoef(
            window_df["mq7_value"].values,
            window_df["mq135_value"].values
        )[0, 1] if len(window_df) > 1 else 0
        row.extend([mq135_recent, mq135_lagged, co_aqi_corr])

        # ── Fitur waktu ──────────────────────────────────────────────
        row.extend([
            target_row["recorded_at"].hour,
            target_row["recorded_at"].dayofweek,
        ])

        feature_rows.append(row)
        target_mq7.append(target_row["mq7_value"])
        target_mq135.append(target_row["mq135_value"])
        target_ph.append(target_row["ph_value"])

    X = np.array(feature_rows)
    y_mq7 = np.array(target_mq7)
    y_mq135 = np.array(target_mq135)
    y_ph = np.array(target_ph)

    logger.info(f"Dataset: {X.shape[0]} sampel, {X.shape[1]} fitur")
    return X, y_mq7, y_mq135, y_ph


# ── Training ──────────────────────────────────────────────────────────────────

def train_model(X_train, y_train, sensor_name: str) -> RandomForestRegressor:
    """Latih satu model Random Forest untuk satu sensor."""
    logger.info(f"Melatih model untuk sensor {sensor_name}...")

    model = RandomForestRegressor(
        n_estimators=100,       # 100 pohon keputusan
        max_depth=15,           # Kedalaman maksimal pohon
        min_samples_split=5,    # Minimal sampel untuk split
        min_samples_leaf=2,     # Minimal sampel di leaf
        random_state=42,
        n_jobs=-1,              # Gunakan semua CPU core
    )

    model.fit(X_train, y_train)
    return model


def evaluate_model(model, X_test, y_test, sensor_name: str):
    """Evaluasi performa model dan tampilkan metrik."""
    y_pred = model.predict(X_test)
    mae = mean_absolute_error(y_test, y_pred)
    r2 = r2_score(y_test, y_pred)

    logger.info(f"  {sensor_name}: MAE={mae:.3f}, R²={r2:.3f}")

    if r2 < 0.3:
        logger.warning(f"  ⚠ R² rendah untuk {sensor_name} — butuh lebih banyak data")
    elif r2 > 0.7:
        logger.info(f"  ✓ Model {sensor_name} performa baik")

    return mae, r2


def save_model(model, model_name: str):
    """Simpan model ke file .pkl."""
    path = MODEL_DIR / f"{model_name}.pkl"
    joblib.dump(model, path)
    logger.info(f"Model disimpan ke: {path}")


# ── Main ──────────────────────────────────────────────────────────────────────

def run_training(device_id: str = None, simulate: bool = False):
    """
    Jalankan proses training lengkap.

    device_id=None   → latih model generik (rf_mq7_generic, rf_mq135_generic, rf_ph_generic)
    device_id='uuid' → latih model spesifik (rf_mq7_<uuid>, dst)
    simulate=True    → pakai data simulasi, tidak perlu DB
    """
    logger.info("=" * 60)
    logger.info("BioSync ML Training")
    logger.info("=" * 60)

    # ── Load data ────────────────────────────────────────────────────
    if simulate:
        logger.info("Mode simulasi: menggunakan data sintetis")
        df = generate_simulated_data(n_days=60)
        suffix = "generic"
    elif device_id:
        logger.info(f"Melatih model spesifik untuk device: {device_id}")
        df = load_data_from_db(device_id=device_id)
        suffix = device_id
    else:
        logger.info("Melatih model generik dari semua device")
        df = load_data_from_db()
        suffix = "generic"

    if len(df) < 100:
        logger.error(
            f"Data terlalu sedikit: {len(df)} baris. "
            "Butuh minimal 100 baris. "
            "Coba jalankan dengan --simulate untuk testing."
        )
        sys.exit(1)

    logger.info(f"Total data: {len(df)} baris")

    # ── Feature engineering ──────────────────────────────────────────
    logger.info("Membangun fitur training...")
    X, y_mq7, y_mq135, y_ph = build_features_and_targets(df)

    if len(X) < 50:
        logger.error("Data tidak cukup setelah windowing. Butuh lebih banyak data historis.")
        sys.exit(1)

    # ── Split train/test ─────────────────────────────────────────────
    # Gunakan 80% training, 20% testing
    # Jangan shuffle — data time-series harus urut
    split_idx = int(len(X) * 0.8)
    X_train, X_test = X[:split_idx], X[split_idx:]
    y_mq7_train, y_mq7_test = y_mq7[:split_idx], y_mq7[split_idx:]
    y_mq135_train, y_mq135_test = y_mq135[:split_idx], y_mq135[split_idx:]
    y_ph_train, y_ph_test = y_ph[:split_idx], y_ph[split_idx:]

    logger.info(f"Split: {len(X_train)} training, {len(X_test)} testing")

    # ── Training ─────────────────────────────────────────────────────
    logger.info("Mulai training model...")
    model_mq7 = train_model(X_train, y_mq7_train, "MQ-7 (CO)")
    model_mq135 = train_model(X_train, y_mq135_train, "MQ-135 (AQI)")
    model_ph = train_model(X_train, y_ph_train, "pH")

    # ── Evaluasi ─────────────────────────────────────────────────────
    logger.info("Evaluasi model pada data testing:")
    evaluate_model(model_mq7, X_test, y_mq7_test, "MQ-7")
    evaluate_model(model_mq135, X_test, y_mq135_test, "MQ-135")
    evaluate_model(model_ph, X_test, y_ph_test, "pH")

    # ── Simpan model ─────────────────────────────────────────────────
    save_model(model_mq7, f"rf_mq7_{suffix}")
    save_model(model_mq135, f"rf_mq135_{suffix}")
    save_model(model_ph, f"rf_ph_{suffix}")

    logger.info("=" * 60)
    logger.info("Training selesai!")
    logger.info(f"Model tersimpan di folder: {MODEL_DIR.absolute()}")
    logger.info("Restart Python Engine agar model baru dimuat.")
    logger.info("=" * 60)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="BioSync ML Training Script")
    parser.add_argument(
        "--device",
        type=str,
        default=None,
        help="UUID device untuk melatih model spesifik (opsional)",
    )
    parser.add_argument(
        "--simulate",
        action="store_true",
        help="Gunakan data simulasi (tidak perlu database)",
    )
    args = parser.parse_args()

    run_training(device_id=args.device, simulate=args.simulate)
