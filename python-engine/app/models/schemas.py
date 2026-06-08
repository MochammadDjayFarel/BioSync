# schemas.py - Mendefinisikan semua schema Pydantic untuk validasi request dan response Python Engine

from pydantic import BaseModel, Field
from datetime import datetime
from typing import Optional


# SensorPoint - Schema untuk satu titik data sensor dalam request prediksi
class SensorPoint(BaseModel):
    mq7_value: float = Field(..., description="Nilai sensor MQ-7 (CO) dalam ppm")
    mq135_value: float = Field(..., description="Nilai sensor MQ-135 (kualitas udara) dalam ppm")
    ph_value: float = Field(..., description="Nilai sensor pH")
    recorded_at: datetime = Field(..., description="Waktu perekaman data (UTC)")


# PredictionRequest - Schema request yang diterima dari Go Backend untuk prediksi
class PredictionRequest(BaseModel):
    device_id: str = Field(..., description="ID unik perangkat ESP32")
    readings: list[SensorPoint] = Field(..., description="List data sensor 24 jam terakhir")


# PredictionResult - Schema hasil prediksi dari model ML
class PredictionResult(BaseModel):
    predicted_mq7: float = Field(..., description="Prediksi nilai MQ-7 untuk hari berikutnya")
    predicted_mq135: float = Field(..., description="Prediksi nilai MQ-135 untuk hari berikutnya")
    predicted_ph: float = Field(..., description="Prediksi nilai pH untuk hari berikutnya")
    confidence_score: float = Field(..., description="Tingkat kepercayaan model (0-1)")


# PredictionResponse - Schema response yang dikembalikan ke Go Backend
class PredictionResponse(BaseModel):
    predicted_mq7: float
    predicted_mq135: float
    predicted_ph: float
    confidence_score: float
    summary: str = Field(..., description="Narasi kondisi lingkungan dari LLM")
    ml_status: str = Field(..., description="Status proses ML: done atau failed")
    llm_status: str = Field(..., description="Status proses LLM: done atau failed")


# HealthResponse - Schema response untuk endpoint health check
class HealthResponse(BaseModel):
    status: str
    message: Optional[str] = None
