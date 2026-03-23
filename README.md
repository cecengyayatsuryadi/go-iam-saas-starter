# 🚀 RBAC & SaaS IAM Starter Template (Go + PostgreSQL)

Template ini adalah **Starter Kit** untuk membangun sistem *Identity and Access Management* (IAM) dengan dukungan *Role-Based Access Control* (RBAC) dan *Multi-Tenancy* (SaaS).

---

## 🛠️ Tech Stack
- **Language:** Go (Golang)
- **Database:** PostgreSQL (via Docker)
- **Driver:** `pgx/v5`
- **Config:** `godotenv`

---

## 🏗️ Struktur Database (IAM + SaaS)
Sistem ini menggunakan 6 tabel inti:
1.  **`tenants`**: Data organisasi/penyewa (Multi-tenancy).
2.  **`users`**: Data pengguna (Login/Signup).
3.  **`roles`**: Peran akses (Admin, Editor, dll).
4.  **`permissions`**: Izin akses spesifik (e.g., `user:create`).
5.  **`user_roles`**: Relasi User ke Role.
6.  **`role_permissions`**: Relasi Role ke Permission.

> Detail skema dan SQL Script ada di file [DATABASE.md](./DATABASE.md).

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
    go run main.go
    ```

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
- **Reset Database:** Jalankan script di bagian `Cleanup` di [DATABASE.md](./DATABASE.md).

---
*Template ini dirancang untuk kecepatan development dan standarisasi sistem keamanan aplikasi.*
