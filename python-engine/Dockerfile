# Dockerfile - Container image untuk Python Engine BioSync

FROM python:3.11-slim

# Set direktori kerja
WORKDIR /app

# Salin requirements dan install dependencies
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Salin semua kode aplikasi
COPY . .

# Buat direktori untuk model ML
RUN mkdir -p trained_models

# Expose port FastAPI
EXPOSE 8000

# Jalankan server uvicorn
CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "8000"]
