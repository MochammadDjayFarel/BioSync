# llm_summarize.py - Menghasilkan narasi kondisi lingkungan
# Mendukung dua provider: Google Gemini (AI Studio) dan OpenAI
# Sistem otomatis fallback ke provider yang tersedia

import os
import logging
from app.models.schemas import PredictionResult

logger = logging.getLogger(__name__)

FALLBACK_SUMMARY = "Ringkasan tidak tersedia saat ini"


# ── Provider detection ─────────────────────────────────────────────────────────

def _get_active_provider() -> str:
    """
    Tentukan provider LLM yang akan dipakai berdasarkan env var.
    Priority: GEMINI → OPENAI → none
    """
    gemini_key = os.getenv("GEMINI_API_KEY", "").strip()
    openai_key = os.getenv("OPENAI_API_KEY", "").strip()

    # Gemini: key valid dimulai AIzaSy
    if gemini_key and gemini_key.startswith("AIzaSy"):
        return "gemini"

    # OpenAI: key valid dimulai sk-
    if openai_key and openai_key.startswith("sk-"):
        return "openai"

    return "none"


# ── Gemini provider ────────────────────────────────────────────────────────────

_gemini_model = None
_gemini_key_cache = None


def _get_gemini_model():
    global _gemini_model, _gemini_key_cache
    try:
        import google.generativeai as genai
    except ImportError:
        return None

    api_key = os.getenv("GEMINI_API_KEY", "").strip()
    if not api_key or not api_key.startswith("AIzaSy"):
        return None

    if _gemini_model is not None and _gemini_key_cache == api_key:
        return _gemini_model

    try:
        genai.configure(api_key=api_key)
        model_name = os.getenv("GEMINI_MODEL", "gemini-1.5-flash")
        _gemini_model = genai.GenerativeModel(model_name)
        _gemini_key_cache = api_key
        logger.info(f"Gemini model '{model_name}' siap")
        return _gemini_model
    except Exception as e:
        logger.error(f"Gagal init Gemini: {e}")
        return None


def _generate_with_gemini(prompt: str, device_id: str) -> str:
    import time
    try:
        import google.generativeai as genai
    except ImportError:
        return FALLBACK_SUMMARY

    model = _get_gemini_model()
    if model is None:
        return FALLBACK_SUMMARY

    for attempt in range(2):
        try:
            resp = model.generate_content(
                prompt,
                generation_config=genai.types.GenerationConfig(
                    max_output_tokens=300,
                    temperature=0.4,
                ),
            )
            if resp.text:
                text = resp.text.strip()
                logger.info(f"[Gemini] Ringkasan berhasil untuk device {device_id}")
                return text
            return FALLBACK_SUMMARY
        except Exception as e:
            err_str = str(e)
            is_quota = "429" in err_str or "quota" in err_str.lower() or "ResourceExhausted" in type(e).__name__
            if is_quota and attempt == 0:
                logger.warning(f"[Gemini] Rate limit, tunggu 35 detik...")
                time.sleep(35)
                continue
            logger.error(f"[Gemini] Error untuk device {device_id}: {type(e).__name__}: {e}")
            return FALLBACK_SUMMARY

    return FALLBACK_SUMMARY


# ── OpenAI provider ────────────────────────────────────────────────────────────

def _generate_with_openai(prompt: str, device_id: str) -> str:
    try:
        from openai import OpenAI
    except ImportError:
        logger.error("openai package belum terinstall. Jalankan: pip install openai")
        return FALLBACK_SUMMARY

    api_key = os.getenv("OPENAI_API_KEY", "").strip()
    if not api_key or not api_key.startswith("sk-"):
        logger.warning("OPENAI_API_KEY tidak valid")
        return FALLBACK_SUMMARY

    model_name = os.getenv("OPENAI_MODEL", "gpt-4o-mini")

    try:
        client = OpenAI(api_key=api_key)
        response = client.chat.completions.create(
            model=model_name,
            messages=[{"role": "user", "content": prompt}],
            max_tokens=300,
            temperature=0.4,
        )
        text = response.choices[0].message.content.strip()
        logger.info(f"[OpenAI] Ringkasan berhasil untuk device {device_id}")
        return text
    except Exception as e:
        logger.error(f"[OpenAI] Error untuk device {device_id}: {type(e).__name__}: {e}")
        return FALLBACK_SUMMARY


# ── Main function ──────────────────────────────────────────────────────────────

def generate_summary(
    device_id: str,
    prediction: PredictionResult,
    avg_mq7: float,
    avg_mq135: float,
    avg_ph: float,
) -> str:
    """
    Generate ringkasan kondisi lingkungan. Pakai Gemini atau OpenAI.
    """
    provider = _get_active_provider()

    if provider == "none":
        logger.warning(
            "Tidak ada LLM provider yang aktif. "
            "Isi GEMINI_API_KEY (AIzaSy...) atau OPENAI_API_KEY (sk-...) di .env"
        )
        return FALLBACK_SUMMARY

    mq7_status = _get_co_status(prediction.predicted_mq7)
    mq135_status = _get_air_quality_status(prediction.predicted_mq135)
    ph_status = _get_ph_status(prediction.predicted_ph)

    prompt = f"""Kamu adalah sistem monitoring kualitas lingkungan BioSync.
Berikan ringkasan kondisi lingkungan besok berdasarkan data prediksi berikut:

Data historis hari ini (rata-rata):
- CO (MQ-7): {avg_mq7:.1f} ppm
- Kualitas Udara (MQ-135): {avg_mq135:.1f} ppm
- pH Air: {avg_ph:.2f}

Prediksi untuk besok:
- CO (MQ-7): {prediction.predicted_mq7:.1f} ppm — {mq7_status}
- Kualitas Udara (MQ-135): {prediction.predicted_mq135:.1f} ppm — {mq135_status}
- pH Air: {prediction.predicted_ph:.2f} — {ph_status}
- Tingkat kepercayaan model: {prediction.confidence_score:.0%}

Tulis ringkasan dalam Bahasa Indonesia, 2-3 kalimat, mudah dipahami masyarakat umum.
Sebutkan kondisi tiap parameter dan rekomendasikan tindakan jika perlu.
Jangan pakai istilah teknis."""

    logger.info(f"Menggunakan provider: {provider}")

    if provider == "gemini":
        result = _generate_with_gemini(prompt, device_id)
        # Kalau Gemini gagal dan ada OpenAI, coba OpenAI sebagai fallback
        if result == FALLBACK_SUMMARY and os.getenv("OPENAI_API_KEY", "").startswith("sk-"):
            logger.warning("[Gemini] Gagal, mencoba OpenAI sebagai fallback...")
            result = _generate_with_openai(prompt, device_id)
        return result

    if provider == "openai":
        return _generate_with_openai(prompt, device_id)

    return FALLBACK_SUMMARY


# ── Status helpers ─────────────────────────────────────────────────────────────

def _get_co_status(value: float) -> str:
    if value < 200:
        return "aman"
    elif value < 500:
        return "perlu perhatian"
    return "berbahaya"


def _get_air_quality_status(value: float) -> str:
    if value < 300:
        return "baik"
    elif value < 600:
        return "sedang"
    return "buruk"


def _get_ph_status(value: float) -> str:
    if 6.5 <= value <= 7.5:
        return "netral (ideal)"
    elif 6.0 <= value < 6.5 or 7.5 < value <= 8.0:
        return "sedikit di luar normal"
    return "tidak normal, perlu penanganan"
