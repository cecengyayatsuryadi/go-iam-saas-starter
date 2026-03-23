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

## 🧹 Cleanup / Reset Script
Gunakan perintah ini jika ingin menghapus semua tabel dan mengulang dari awal (Urutan penghapusan penting karena adanya *Foreign Key*).

```sql
DROP TABLE IF EXISTS role_permissions CASCADE;
DROP TABLE IF EXISTS user_roles CASCADE;
DROP TABLE IF EXISTS permissions CASCADE;
DROP TABLE IF EXISTS roles CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS tenants CASCADE;
```

---

## 🚀 SQL Script (PostgreSQL)

```sql
CREATE TABLE tenants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    domain VARCHAR(100) UNIQUE,
    subscription_plan VARCHAR(20) DEFAULT 'free',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT REFERENCES tenants(id) ON DELETE SET NULL,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE permissions (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    description TEXT
);

CREATE TABLE user_roles (
    user_id BIGINT REFERENCES users(id) ON DELETE CASCADE,
    role_id BIGINT REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE TABLE role_permissions (
    role_id BIGINT REFERENCES roles(id) ON DELETE CASCADE,
    permission_id BIGINT REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE tenants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    domain VARCHAR(100) UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
```