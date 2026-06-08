# main.py - Entry point FastAPI untuk Python Engine BioSync

import logging
import os
from fastapi import FastAPI
from dotenv import load_dotenv
from app.routes import predict
from app.routes import debug

# Muat konfigurasi dari file .env
load_dotenv()

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(name)s - %(message)s",
)

logger = logging.getLogger(__name__)

app = FastAPI(
    title="BioSync Python Engine",
    description="Engine ML dan LLM untuk sistem monitoring lingkungan BioSync",
    version="1.0.0",
)

app.include_router(predict.router, tags=["Prediction"])
app.include_router(debug.router, tags=["Debug"])


@app.get("/health", tags=["Health"])
async def health_check():
    return {"status": "ok", "message": "BioSync Python Engine berjalan normal"}


@app.on_event("startup")
async def startup_event():
    logger.info("=" * 50)
    logger.info("BioSync Python Engine berhasil dimulai")
    logger.info(f"Model directory: {os.getenv('MODEL_DIR', 'trained_models')}")

    api_key = os.getenv("GEMINI_API_KEY", "")
    model_name = os.getenv("GEMINI_MODEL", "gemini-1.5-flash")

    if not api_key or api_key.startswith("isi-"):
        logger.warning("GEMINI_API_KEY belum diisi — LLM dinonaktifkan, ringkasan tidak akan dibuat")
        logger.warning("Isi GEMINI_API_KEY di python-engine/.env lalu restart")
    else:
        logger.info(f"Gemini dikonfigurasi — model: {model_name}")
        logger.info("Test LLM: buka http://localhost:8000/test-llm")

    logger.info("=" * 50)
