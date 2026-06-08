# debug.py - Endpoint debug untuk test LLM langsung

import os
import logging
import google.generativeai as genai
from fastapi import APIRouter
from app.models.schemas import PredictionResult

logger = logging.getLogger(__name__)
router = APIRouter()


@router.get("/test-llm", tags=["Debug"])
async def test_llm():
    """
    Test Gemini secara langsung — tampilkan error detail kalau gagal.
    Buka: http://localhost:8000/test-llm
    """
    api_key = os.getenv("GEMINI_API_KEY", "").strip()
    model_name = os.getenv("GEMINI_MODEL", "gemini-1.5-flash")

    # Cek API key
    if not api_key or api_key.startswith("isi-"):
        return {
            "status": "error",
            "step": "config",
            "error": "GEMINI_API_KEY belum diisi di python-engine/.env",
            "api_key_set": False,
            "model": model_name,
        }

    # Coba inisialisasi Gemini
    try:
        genai.configure(api_key=api_key)
        model = genai.GenerativeModel(model_name)
    except Exception as e:
        return {
            "status": "error",
            "step": "init_model",
            "error": f"{type(e).__name__}: {str(e)}",
            "api_key_prefix": api_key[:10] + "...",
            "model": model_name,
        }

    # Coba kirim request ke Gemini
    try:
        response = model.generate_content(
            "Balas hanya dengan kata: OK",
            generation_config=genai.types.GenerationConfig(
                max_output_tokens=10,
                temperature=0.1,
            ),
        )

        if not response.text:
            return {
                "status": "error",
                "step": "generate",
                "error": "Response kosong dari Gemini",
                "finish_reason": str(response.candidates[0].finish_reason) if response.candidates else "unknown",
                "model": model_name,
            }

        # Berhasil ping — sekarang coba generate summary
        from app.services.llm_summarize import generate_summary
        dummy = PredictionResult(
            predicted_mq7=45.0,
            predicted_mq135=120.0,
            predicted_ph=7.2,
            confidence_score=0.85,
        )
        summary = generate_summary("test-device", dummy, 42.0, 115.0, 7.1)

        from app.services.llm_summarize import FALLBACK_SUMMARY
        success = summary != FALLBACK_SUMMARY

        return {
            "status": "ok" if success else "error",
            "step": "full_test",
            "ping_response": response.text.strip(),
            "summary_preview": summary[:120] if success else summary,
            "is_fallback": not success,
            "model": model_name,
            "api_key_prefix": api_key[:10] + "...",
        }

    except Exception as e:
        # Tampilkan error detail lengkap
        import traceback
        tb = traceback.format_exc()
        logger.error(f"[TEST-LLM] Error: {tb}")
        return {
            "status": "error",
            "step": "generate",
            "error_type": type(e).__name__,
            "error_message": str(e),
            "traceback_last_line": tb.strip().split("\n")[-1],
            "model": model_name,
            "api_key_prefix": api_key[:10] + "...",
            "hint": _get_hint(e),
        }


def _get_hint(e: Exception) -> str:
    msg = str(e).lower()
    if "api_key" in msg or "api key" in msg or "invalid" in msg:
        return "API key tidak valid. Buat key baru di https://aistudio.google.com/app/apikey — key harus dimulai AIzaSy..."
    if "quota" in msg or "rate" in msg or "limit" in msg:
        return "Quota habis. Tunggu beberapa menit atau cek https://aistudio.google.com"
    if "not found" in msg or "404" in msg:
        return "Model tidak ditemukan. Buka http://localhost:8000/list-models untuk lihat model yang tersedia"
    if "permission" in msg or "403" in msg or "forbidden" in msg:
        return "API key tidak punya akses. Pastikan key dari https://aistudio.google.com/app/apikey (bukan Vertex AI)"
    if "network" in msg or "connection" in msg or "timeout" in msg:
        return "Masalah koneksi internet"
    if "aq." in os.getenv("GEMINI_API_KEY", "").lower()[:5]:
        return "Key AQ.xxx adalah Vertex AI key — SALAH. Buat key baru di https://aistudio.google.com/app/apikey"
    return "Lihat error_message di atas"


@router.get("/list-models", tags=["Debug"])
async def list_models():
    """
    Tampilkan semua model Gemini yang tersedia dengan API key ini.
    Buka: http://localhost:8000/list-models
    """
    api_key = os.getenv("GEMINI_API_KEY", "").strip()

    if not api_key or api_key.startswith("GANTI_") or api_key.startswith("isi-"):
        return {"status": "error", "message": "API key belum diisi"}

    try:
        genai.configure(api_key=api_key)
        models = genai.list_models()
        available = [
            {
                "name": m.name,
                "display_name": m.display_name,
                "supported_methods": m.supported_generation_methods,
            }
            for m in models
            if "generateContent" in m.supported_generation_methods
        ]
        return {
            "status": "ok",
            "api_key_prefix": api_key[:10] + "...",
            "total_models": len(available),
            "models": available,
        }
    except Exception as e:
        return {
            "status": "error",
            "error": f"{type(e).__name__}: {str(e)}",
        }
