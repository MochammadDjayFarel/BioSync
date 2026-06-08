# preprocessing.py - Melakukan preprocessing dan normalisasi data sensor sebelum masuk ke model ML

import pandas as pd
import numpy as np
from datetime import datetime
from typing import List
from app.models.schemas import SensorPoint


# SENSOR_RANGES - Konstanta range valid untuk setiap sensor
SENSOR_RANGES = {
    "mq7_value": (1.0, 1000.0),
    "mq135_value": (10.0, 1000.0),
    "ph_value": (0.0, 14.0),
}


# prepare_features - Mengubah list data sensor menjadi DataFrame siap pakai untuk model ML
# Parameter readings: list objek SensorPoint dari request
# Return: DataFrame dengan fitur-fitur yang sudah diekstrak
def prepare_features(readings: List[SensorPoint]) -> pd.DataFrame:
    # Konversi list readings ke DataFrame
    data = [{
        "mq7_value": r.mq7_value,
        "mq135_value": r.mq135_value,
        "ph_value": r.ph_value,
        "recorded_at": r.recorded_at,
    } for r in readings]

    df = pd.DataFrame(data)

    # Pastikan kolom waktu bertipe datetime
    df["recorded_at"] = pd.to_datetime(df["recorded_at"], utc=True)
    df = df.sort_values("recorded_at").reset_index(drop=True)

    # Ekstrak fitur waktu dari kolom recorded_at
    df["hour"] = df["recorded_at"].dt.hour
    df["minute"] = df["recorded_at"].dt.minute
    df["day_of_week"] = df["recorded_at"].dt.dayofweek

    return df


# extract_statistical_features - Mengekstrak fitur statistik dari data sensor
# Fitur ini digunakan sebagai input ke model Random Forest
# Parameter df: DataFrame hasil prepare_features
# Return: array numpy berisi fitur statistik
def extract_statistical_features(df: pd.DataFrame) -> np.ndarray:
    features = []

    # Fitur statistik untuk setiap sensor
    for sensor in ["mq7_value", "mq135_value", "ph_value"]:
        if sensor in df.columns:
            values = df[sensor].values
            features.extend([
                np.mean(values),       # Rata-rata
                np.std(values),        # Standar deviasi
                np.min(values),        # Nilai minimum
                np.max(values),        # Nilai maksimum
                np.median(values),     # Nilai median
                # Persentil 25 dan 75 untuk distribusi
                np.percentile(values, 25),
                np.percentile(values, 75),
                # Tren: rata-rata 6 jam terakhir vs rata-rata keseluruhan
                np.mean(values[-72:]) if len(values) >= 72 else np.mean(values),
            ])

    # Tambahkan fitur jumlah data poin
    features.append(len(df))

    return np.array(features).reshape(1, -1)


# clip_to_valid_range - Memastikan nilai prediksi berada dalam range yang wajar
# Parameter value: Nilai prediksi
# Parameter sensor_name: Nama sensor untuk mengambil range yang sesuai
# Return: Nilai yang sudah dibatasi dalam range valid
def clip_to_valid_range(value: float, sensor_name: str) -> float:
    if sensor_name in SENSOR_RANGES:
        min_val, max_val = SENSOR_RANGES[sensor_name]
        return float(np.clip(value, min_val, max_val))
    return value


# calculate_simple_prediction - Menghitung prediksi sederhana menggunakan rata-rata bergerak
# Digunakan sebagai fallback jika model ML belum tersedia
# Parameter df: DataFrame berisi data sensor historis
# Return: dict berisi prediksi nilai mq7, mq135, dan ph
def calculate_simple_prediction(df: pd.DataFrame) -> dict:
    # Gunakan rata-rata 6 jam terakhir sebagai prediksi baseline
    last_72 = df.tail(72) if len(df) >= 72 else df

    return {
        "predicted_mq7": clip_to_valid_range(float(last_72["mq7_value"].mean()), "mq7_value"),
        "predicted_mq135": clip_to_valid_range(float(last_72["mq135_value"].mean()), "mq135_value"),
        "predicted_ph": clip_to_valid_range(float(last_72["ph_value"].mean()), "ph_value"),
        "confidence_score": 0.5,  # Kepercayaan rendah untuk prediksi baseline
    }
