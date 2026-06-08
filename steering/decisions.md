# Keputusan Arsitektur BioSync

## Alur Data
- ESP32 kirim data sensor ke MQTT broker setiap 5 menit
- Go subscribe ke MQTT, validasi range sensor, simpan ke PostgreSQL
- Batch prediction berjalan otomatis jam 00.00 via cron
- Go memanggil Python engine via HTTP untuk proses ML dan LLM
- Python engine return hasil prediksi + narasi ke Go
- Go simpan hasil ke DB dan sajikan ke frontend via REST API

## Prediksi
- Algoritma ML: Random Forest (scikit-learn)
- Data input: 288 data poin per device per hari (setiap 5 menit)
- Kalau data kurang dari 24 jam, tetap lakukan prediksi dengan data yang ada
- Kalau Python engine tidak response dalam 30 detik, tandai sebagai failed
- Kalau LLM gagal, tampilkan fallback text: "Ringkasan tidak tersedia saat ini"
- Status ML dan LLM disimpan terpisah di tabel predictions

## Autentikasi
- Frontend pakai JWT (access token, tidak ada refresh token untuk MVP)
- ESP32 pakai API key unik per device
- Admin dibuat via seeder, tidak ada halaman register
- User dibuat oleh admin lewat dashboard

## Role
- Admin: kelola semua device dan user, lihat semua data
- User: hanya lihat data device yang di-assign kepadanya
- 1 device di-assign ke 1 user (bukan many-to-many)

## Validasi Sensor
- MQ-7 (CO): 1 - 1000 ppm
- MQ-135: 10 - 1000 ppm
- PH-4502C: 0 - 14
- Data di luar range ditolak dan tidak disimpan ke DB

## Scheduler
- Production: cron otomatis jam 00.00
- Development: manual trigger via POST /api/v1/admin/predictions/trigger
- Cron development bisa diset setiap 5 menit via ENV flag

## Timestamp
- Semua timestamp di DB menggunakan UTC
- Konversi ke WIB (UTC+7) dilakukan di sisi frontend

## Naming
- Nama proyek: BioSync
- Go module: biosync/backend
- Python package: biosync-python-engine
- Database: biosync_db
- MQTT topic: biosync/devices/{device_id}/data

## Format Response API
- Sukses: { "success": true, "data": {...}, "message": "OK" }
- Error: { "success": false, "data": null, "message": "pesan error" }
- List: { "success": true, "data": [...], "meta": { "total": 0, "page": 1, "limit": 20 } }

## Code Style
- Semua komentar menggunakan Bahasa Indonesia
- Setiap struct, fungsi, handler, dan logic penting wajib diberi komentar
- Format komentar Go: // NamaFungsi - penjelasan singkat apa yang dilakukan
- Format komentar Python: # NamaFungsi - penjelasan singkat apa yang dilakukan
- Yang wajib diberi komentar: struct/model, fungsi, endpoint handler,
  validasi, kalkulasi, kondisi kompleks, konfigurasi penting