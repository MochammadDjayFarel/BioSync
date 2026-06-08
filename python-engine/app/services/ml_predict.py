# ml_predict.py - Melakukan prediksi nilai sensor menggunakan model Random Forest

import os
import logging
import numpy as np
import joblib
from pathlib import Path
from typing import List
from app.models.schemas import SensorPoint, PredictionResult
from app.utils.preprocessing import (
    prepare_features,
    extract_statistical_features,
    calculate_simple_prediction,
    clip_to_valid_range,
)

logger = logging.getLogger(__name__)

# Direktori tempat menyimpan model yang sudah dilatih
MODEL_DIR = os.getenv("MODEL_DIR", "trained_models")


# load_model - Memuat model ML dari file .pkl jika tersedia
# Parameter model_name: Nama file model (tanpa ekstensi)
# Return: model yang sudah dimuat, atau None jika tidak ditemukan
def load_model(model_name: str):
    model_path = Path(MODEL_DIR) / f"{model_name}.pkl"
    if model_path.exists():
        try:
            model = joblib.load(model_path)
            logger.info(f"Model {model_name} berhasil dimuat dari {model_path}")
            return model
        except Exception as e:
            logger.error(f"Gagal memuat model {model_name}: {e}")
    return None


# predict - Melakukan prediksi nilai sensor untuk hari berikutnya menggunakan Random Forest
# Parameter device_id: ID unik perangkat ESP32
# Parameter readings: list data sensor 24 jam terakhir
# Return: PredictionResult berisi nilai prediksi dan confidence score
def predict(device_id: str, readings: List[SensorPoint]) -> PredictionResult:
    logger.info(f"Memulai prediksi untuk device {device_id} dengan {len(readings)} data poin")

    # Persiapkan data dengan preprocessing
    df = prepare_features(readings)

    # Coba muat model Random Forest untuk setiap sensor
    model_mq7 = load_model(f"rf_mq7_{device_id}")
    model_mq135 = load_model(f"rf_mq135_{device_id}")
    model_ph = load_model(f"rf_ph_{device_id}")

    # Jika tidak ada model yang tersedia, coba model generik
    if model_mq7 is None:
        model_mq7 = load_model("rf_mq7_generic")
    if model_mq135 is None:
        model_mq135 = load_model("rf_mq135_generic")
    if model_ph is None:
        model_ph = load_model("rf_ph_generic")

    # Jika model masih tidak tersedia, gunakan prediksi sederhana
    if model_mq7 is None or model_mq135 is None or model_ph is None:
        logger.warning(
            f"Model ML tidak tersedia untuk device {device_id}, "
            "menggunakan prediksi berbasis rata-rata bergerak"
        )
        simple_pred = calculate_simple_prediction(df)
        return PredictionResult(
            predicted_mq7=simple_pred["predicted_mq7"],
            predicted_mq135=simple_pred["predicted_mq135"],
            predicted_ph=simple_pred["predicted_ph"],
            confidence_score=simple_pred["confidence_score"],
        )

    # Ekstrak fitur statistik untuk input ke model
    features = extract_statistical_features(df)

    # Jalankan prediksi menggunakan model Random Forest
    try:
        predicted_mq7 = float(model_mq7.predict(features)[0])
        predicted_mq135 = float(model_mq135.predict(features)[0])
        predicted_ph = float(model_ph.predict(features)[0])

        # Hitung confidence score dari rata-rata skor semua model
        confidence_scores = []
        for model in [model_mq7, model_mq135, model_ph]:
            if hasattr(model, "estimators_"):
                # Random Forest: hitung variance prediksi semua estimator
                individual_preds = np.array([
                    est.predict(features)[0] for est in model.estimators_
                ])
                # Confidence berbanding terbalik dengan variance relatif
                variance = np.std(individual_preds) / (np.mean(np.abs(individual_preds)) + 1e-10)
                confidence_scores.append(max(0.0, 1.0 - variance))

        confidence_score = float(np.mean(confidence_scores)) if confidence_scores else 0.75

        # Pastikan nilai prediksi dalam range yang valid
        return PredictionResult(
            predicted_mq7=clip_to_valid_range(predicted_mq7, "mq7_value"),
            predicted_mq135=clip_to_valid_range(predicted_mq135, "mq135_value"),
            predicted_ph=clip_to_valid_range(predicted_ph, "ph_value"),
            confidence_score=min(1.0, max(0.0, confidence_score)),
        )

    except Exception as e:
        logger.error(f"Error saat menjalankan prediksi ML: {e}")
        # Fallback ke prediksi sederhana jika model gagal
        simple_pred = calculate_simple_prediction(df)
        return PredictionResult(
            predicted_mq7=simple_pred["predicted_mq7"],
            predicted_mq135=simple_pred["predicted_mq135"],
            predicted_ph=simple_pred["predicted_ph"],
            confidence_score=simple_pred["confidence_score"],
        )
