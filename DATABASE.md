# 🗄️ Rancangan Database IAM (Identity and Access Management)

Sistem ini menggunakan model **RBAC (Role-Based Access Control)** yang memungkinkan satu User memiliki banyak Role, dan satu Role memiliki banyak Permission.

---

## 1. Tabel `users`
Menyimpan informasi utama identitas pengguna.

| Kolom | Tipe Data | Deskripsi |
| :--- | :--- | :--- |
| `id` | `BIGSERIAL` (PK) | Auto-increment ID unik. |
| `username` | `VARCHAR(50)` | Username unik untuk login. |
| `email` | `VARCHAR(100)` | Alamat email unik. |
| `password_hash` | `TEXT` | Password yang sudah di-hash (Bcrypt/Argon2). |
| `is_active` | `BOOLEAN` | Status akun aktif atau dinonaktifkan. |
| `last_login` | `TIMESTAMP` | Terakhir kali user masuk ke sistem. |
| `created_at` | `TIMESTAMP` | Waktu registrasi. |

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

## 🚀 SQL Script (PostgreSQL)

```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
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
```
