# 🚀 RBAC & SaaS IAM Starter Template (Go + PostgreSQL)

Template ini adalah **Starter Kit** untuk membangun sistem *Identity and Access Management* (IAM) dengan dukungan *Role-Based Access Control* (RBAC) dan *Multi-Tenancy* (SaaS).

---

## 🛠️ Tech Stack
- **Language:** Go (Golang)
- **Database:** PostgreSQL (via Docker)
- **Migrations:** `golang-migrate`
- **Driver:** `pgx/v5`
- **Logging:** `zerolog`
- **Documentation:** `swaggo` (Swagger)
- **Testing:** `testify`
- **Config:** `godotenv`

---

## ✨ Fitur Utama
1.  **Multi-Tenancy (SaaS)**: Isolasi data antar organisasi.
2.  **RBAC**: Otorisasi granular berbasis izin.
3.  **Secure Auth**: JWT dengan dukungan **Refresh Token** (Token Rotation).
4.  **Database Migrations**: Skema database terkelola secara otomatis.
5.  **Structured Logging**: Log berformat JSON untuk kemudahan monitoring.
6.  **Interactive API Docs**: Dokumentasi Swagger terintegrasi.
7.  **Automated Testing**: Unit test untuk logika krusial.

---

## 🚀 Cara Menjalankan Project (Local)
1.  **Copy file env:**
    ```bash
    cp .env.example .env
    ```
2.  **Jalankan Database via Docker:**
    ```bash
    docker compose up -d
    ```
3.  **Jalankan Aplikasi Go:**
    ```bash
    go run cmd/iam/main.go
    ```
4.  **Akses Swagger UI:**
    Buka `http://localhost:8080/swagger/index.html` di browser.

---

## 🧪 Testing
Jalankan semua unit test dengan perintah:
```bash
go test ./...
```

---

## 🏗️ Migrations
Migrations dijalankan secara otomatis saat aplikasi dimulai. Jika ingin menambah tabel baru, tambahkan file `.sql` baru di folder `migrations/`.

---

## 🔄 Cara Menggunakan Sebagai Template (Proyek Baru)
Jika kamu ingin membuat proyek baru menggunakan template ini ("Gonta-ganti Proyek"), ikuti langkah ini:

1.  **Copy Folder:** Salin seluruh folder ini ke direktori proyek baru kamu.
2.  **Ubah Nama Project di Go:**
    ```bash
    # Ganti 'iam' dengan nama proyek baru kamu
    go mod edit -module nama-proyek-baru
    ```
3.  **Ganti Konfigurasi Docker (`docker-compose.yml`):**
    Agar tidak bentrok dengan proyek lama, ubah bagian ini:
    - `container_name`: misal `proyek-b-db`
    - `ports`: misal `"5433:5432"` (Ganti port host di sebelah kiri)
4.  **Ubah Environment (`.env`):**
    Ganti `DB_NAME` atau `DB_USER` sesuai keinginan.
5.  **Re-init Git:**
    ```bash
    rm -rf .git
    git init
    ```

---

## 🧹 Perintah Cepat (Cheat Sheet)
- **Cek Status Container:** `docker compose ps`
- **Masuk ke DB Console:** `docker compose exec db psql -U admin -d iam_db`
- **Lihat Tabel:** `\dt` (di dalam psql console)
- **Update Swagger Docs:** `go run github.com/swaggo/swag/cmd/swag init -g cmd/iam/main.go`
- **Reset Database:** Jalankan script di bagian `Cleanup` di [DATABASE.md](./DATABASE.md).

---
*Template ini dirancang untuk kecepatan development dan standarisasi sistem keamanan aplikasi.*
