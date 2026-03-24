# 🗄️ Rancangan Database IAM & SaaS (Multi-Tenancy)

Sistem ini menggunakan model **RBAC (Role-Based Access Control)** dan mendukung **Multi-Tenancy** agar bisa digunakan sebagai SaaS.

---

## 1. Tabel `tenants`
Menyimpan data penyewa (perusahaan/organisasi) yang berlangganan.

| Kolom | Tipe Data | Deskripsi |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL` (PK) | ID unik tenant. |
| `name` | `VARCHAR(100)` | Nama organisasi/perusahaan. |
| `domain` | `VARCHAR(100)` | Domain unik (e.g., `company_a.myapp.com`). |
| `subscription_plan` | `VARCHAR(20)` | Plan langganan (e.g., `free`, `pro`). |
| `created_at` | `TIMESTAMP` | Waktu organisasi terdaftar. |

---

## 2. Tabel `users`
Menyimpan informasi utama identitas pengguna.

| Kolom | Tipe Data | Deskripsi |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL` (PK) | Auto-increment ID unik. |
| `tenant_id` | `BIGINT` (FK) | Relasi ke `tenants.id` (Wajib untuk SaaS). |
| `username` | `VARCHAR(50)` | Username unik untuk login. |
| `email` | `VARCHAR(100)` | Alamat email unik. |
| `password_hash` | `TEXT` | Password yang sudah di-hash. |
| `is_active` | `BOOLEAN` | Status akun aktif atau dinonaktifkan. |
| `created_at` | `TIMESTAMP` | Waktu registrasi. |

---

## 3. Tabel `roles`
... (sisanya sama) ...

---

## 2. Tabel `roles`
Menyimpan daftar peran atau tingkatan akses dalam sistem.

| Kolom | Tipe Data | Deskripsi |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL` (PK) | ID unik untuk role. |
| `name` | `VARCHAR(50)` | Nama role (e.g., `admin`, `editor`, `viewer`). |
| `description` | `TEXT` | Penjelasan fungsi role tersebut. |

---

## 3. Tabel `permissions`
Menyimpan aksi-aksi spesifik yang bisa dilakukan dalam aplikasi.

| Kolom | Tipe Data | Deskripsi |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL` (PK) | ID unik untuk izin. |
| `name` | `VARCHAR(100)` | Kode izin (e.g., `user:create`, `report:export`). |
| `description` | `TEXT` | Penjelasan apa yang diizinkan. |

---

## 4. Tabel Relasi (Many-to-Many)

### Tabel `user_roles`
Menghubungkan Pengguna dengan Peran mereka.
*   **Foreign Key**: `user_id` (ke `users.id`), `role_id` (ke `roles.id`).

### Tabel `role_permissions`
Menentukan izin apa saja yang dimiliki oleh sebuah Peran.
*   **Foreign Key**: `role_id` (ke `roles.id`), `permission_id` (ke `permissions.id`).

---

## 5. Tabel `refresh_tokens`
Menyimpan token untuk memperbarui *Access Token* JWT.

| Kolom | Tipe Data | Deskripsi |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL` (PK) | ID unik token. |
| `user_id` | `BIGINT` (FK) | Relasi ke `users.id`. |
| `token` | `TEXT` (Unique) | String token refresh. |
| `expires_at` | `TIMESTAMP` | Waktu kadaluarsa token. |
| `created_at` | `TIMESTAMP` | Waktu pembuatan. |

---

## 🏗️ Migrations
Sistem ini menggunakan **golang-migrate** untuk mengelola skema database. Semua file migrasi berada di direktori `migrations/`.

Perubahan skema dilakukan secara otomatis saat aplikasi dijalankan melalui `database.InitDB()`.

---

## 🧹 Cleanup / Reset Script
Gunakan perintah ini jika ingin menghapus semua tabel dan mengulang dari awal (Urutan penghapusan penting karena adanya *Foreign Key*).

```sql
DROP TABLE IF EXISTS refresh_tokens CASCADE;
DROP TABLE IF EXISTS role_permissions CASCADE;
DROP TABLE IF EXISTS user_roles CASCADE;
DROP TABLE IF EXISTS permissions CASCADE;
DROP TABLE IF EXISTS roles CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS tenants CASCADE;
```

---

## 🚀 SQL Script (PostgreSQL)
> Catatan: Gunakan file migrasi untuk perubahan di lingkungan produksi.

```sql
-- ... (existing tables) ...

CREATE TABLE refresh_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    token TEXT UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```