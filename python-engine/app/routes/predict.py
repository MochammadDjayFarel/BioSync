# predict.py - Endpoint HTTP untuk menerima request prediksi dari Go Backend

import logging
import numpy as np
from fastapi import APIRouter, HTTPException
from app.models.schemas import PredictionRequest, PredictionResponse, PredictionResult
from app.services import ml_predict, llm_summarize

logger = logging.getLogger(__name__)

router = APIRouter()


@router.post("/predict", response_model=PredictionResponse)
async def predict_endpoint(request: PredictionRequest):
    """
    Menerima data sensor dari Go Backend, jalankan ML + LLM.
    Selalu return 200 — error ditangani dengan fallback.
    """
    logger.info(
        f"[PREDICT] Request masuk: device={request.device_id}, "
        f"jumlah_data={len(request.readings)}"
    )

    if not request.readings:
        raise HTTPException(status_code=400, detail="Data sensor tidak boleh kosong")

    ml_status = "done"
    llm_status = "done"

    # ── ML Prediction ──────────────────────────────────────────────────
    try:
        prediction_result = ml_predict.predict(request.device_id, request.readings)
        logger.info(
            f"[PREDICT] ML selesai: mq7={prediction_result.predicted_mq7:.1f}, "
            f"mq135={prediction_result.predicted_mq135:.1f}, "
            f"ph={prediction_result.predicted_ph:.2f}, "
            f"confidence={prediction_result.confidence_score:.2f}"
        )
    except Exception as e:
        logger.error(f"[PREDICT] ML gagal untuk device {request.device_id}: {e}")
        mq7_avg = float(np.mean([r.mq7_value for r in request.readings]))
        mq135_avg = float(np.mean([r.mq135_value for r in request.readings]))
        ph_avg = float(np.mean([r.ph_value for r in request.readings]))
        prediction_result = PredictionResult(
            predicted_mq7=mq7_avg,
            predicted_mq135=mq135_avg,
            predicted_ph=ph_avg,
            confidence_score=0.5,
        )
        ml_status = "failed"

    # ── Hitung rata-rata historis untuk konteks LLM ────────────────────
    avg_mq7 = float(np.mean([r.mq7_value for r in request.readings]))
    avg_mq135 = float(np.mean([r.mq135_value for r in request.readings]))
    avg_ph = float(np.mean([r.ph_value for r in request.readings]))

    # ── LLM Summary ────────────────────────────────────────────────────
    logger.info(f"[PREDICT] Memulai LLM untuk device {request.device_id}...")
    try:
        summary = llm_summarize.generate_summary(
            device_id=request.device_id,
            prediction=prediction_result,
            avg_mq7=avg_mq7,
            avg_mq135=avg_mq135,
            avg_ph=avg_ph,
        )

        if summary == llm_summarize.FALLBACK_SUMMARY:
            llm_status = "failed"
            logger.warning(f"[PREDICT] LLM gagal untuk device {request.device_id} — menggunakan fallback")
        else:
            logger.info(f"[PREDICT] LLM berhasil untuk device {request.device_id}: '{summary[:60]}...'")

    except Exception as e:
        logger.error(f"[PREDICT] LLM exception untuk device {request.device_id}: {e}")
        summary = llm_summarize.FALLBACK_SUMMARY
        llm_status = "failed"

    logger.info(
        f"[PREDICT] Selesai: device={request.device_id}, "
        f"ml={ml_status}, llm={llm_status}"
    )

    return PredictionResponse(
        predicted_mq7=prediction_result.predicted_mq7,
        predicted_mq135=prediction_result.predicted_mq135,
        predicted_ph=prediction_result.predicted_ph,
        confidence_score=prediction_result.confidence_score,
        summary=summary,
        ml_status=ml_status,
        llm_status=llm_status,
    )
