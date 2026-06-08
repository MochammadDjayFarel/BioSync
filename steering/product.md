# BioSync

## Deskripsi Proyek
BioSync adalah sistem monitoring lingkungan berbasis IoT yang menerima data
dari perangkat ESP32 dengan sensor MQ-7, MQ-135, dan PH-4502C. Data sensor
dikirim ke server backend, disimpan ke database, lalu diprediksi menggunakan
Machine Learning dan dirangkum oleh LLM untuk disajikan ke pengguna.

## Tujuan
- Menerima dan menyimpan data sensor dari banyak perangkat ESP32
- Memprediksi kondisi lingkungan untuk hari berikutnya setiap jam 00.00
- Menyajikan hasil prediksi dalam bentuk narasi yang mudah dipahami
- Memberikan peringatan otomatis jika sensor melebihi batas aman

## Pengguna
- Admin: mengelola perangkat, mengelola user, memantau semua data
- User: melihat data sensor dan prediksi perangkat yang di-assign kepadanya

## Scope MVP
- Versi prototipe untuk keperluan lomba
- Dijalankan secara lokal (localhost)
- Tidak ada fitur deployment cloud
- Tidak ada self-register, user dibuat oleh admin
- Admin dibuat via seeder

## Tim
- Backend: Go (Fiber) + Python (FastAPI + ML)
- Frontend: Tim terpisah, backend cukup sediakan REST API