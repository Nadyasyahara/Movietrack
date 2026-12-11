# MovieTrack — Sistem Manajemen Koleksi Film dan Series

Backend REST API untuk mengelola katalog film dan series, genre, watchlist pribadi (status tontonan dan progress episode), serta ulasan dan rating pengguna.

## Tech Stack
- **Language**: Golang (`go 1.27.2`)
- **Database**: MySQL / Laragon (`github.com/go-sql-driver/mysql` + `database/sql`)
- **Routing**: Chi (`github.com/go-chi/chi/v5`)
- **Authentication**: JSON Web Token (`github.com/golang-jwt/jwt/v5`) + `bcrypt`
- **API Testing**: Postman (`docs/MovieTrack.postman_collection.json`) & Hoppscotch (`docs/MovieTrack.hoppscotch_collection.json`)

## Struktur Database (6 Tabel Ringkas)
1. `users` — Data akun pengguna (`id`, `username`, `email`, `password_hash`, `created_at`)
2. `genres` — Daftar kategori film/series (`id`, `name`)
3. `titles` — Katalog film & series (`id`, `title`, `type`, `release_year`, `total_episodes`, `created_by`, `created_at`)
4. `title_genres` — Relasi *many-to-many* antara `titles` dan `genres` (`title_id`, `genre_id`)
5. `watchlists` — Koleksi & progress tontonan pengguna (`id`, `user_id`, `title_id`, `status`, `watched_episodes`, `updated_at`)
6. `reviews` — Rating (1–10) & komentar pengguna (`id`, `user_id`, `title_id`, `rating`, `comment`, `created_at`)

## Cara Menjalankan di Laragon (MySQL)

### 1. Jalankan MySQL di Laragon
Buka **Laragon** dan klik **Start All** (pastikan service **MySQL** aktif di port `3306`).

Anda bisa membuat database langsung di **Terminal Laragon**:
```sql
mysql -u root
CREATE DATABASE IF NOT EXISTS movietrack CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE movietrack;

CREATE DATABASE IF NOT EXISTS movietrack
CHARACTER SET utf8mb4
COLLATE utf8mb4_unicode_ci;

USE movietrack;

> **Catatan:** Saat server Go dijalankan (`go run ./cmd/main.go`), aplikasi juga otomatis memastikan database `movietrack` dan 6 tabel kosong sudah tersedia. Jika ingin mengisi data contoh opsional, Anda bisa menjalankan `SOURCE D:/Submission-Nadya/migrations/002_seed_data.sql;`.

### 2. Konfigurasi Environment
Salin `.env.example` menjadi `.env` (default sudah cocok untuk MySQL Laragon: user `root`, password kosong):
```powershell
Copy-Item .env.example .env
```
Catatan: JWT_SECRET wajib memiliki minimal 32 karakter. Gunakan secret yang berbeda untuk setiap lingkungan dan jangan membagikan file .env.

### 3. Jalankan Server
```bash
go run ./cmd/main.go
```
Server berjalan di `http://localhost:8080`.

### 4. Jalankan Unit Test
```bash
go test ./...
```

## Ringkasan Endpoint API

| Group | Method | Endpoint | Auth | Deskripsi |
| :--- | :--- | :--- | :--- | :--- |
| Health | `GET` | `/health` | Publik | Cek status server |
| Auth | `POST` | `/api/v1/auth/register` | Publik | Registrasi akun baru |
| Auth | `POST` | `/api/v1/auth/login` | Publik | Login & mendapatkan JWT token |
| Auth | `GET` | `/api/v1/auth/me` | JWT | Lihat profil pengguna aktif |
| Auth | `PUT` | `/api/v1/auth/me` | JWT | Update profil pengguna aktif |
| Genres | `GET` | `/api/v1/genres` | Publik | Daftar semua genre |
| Genres | `GET` | `/api/v1/genres/{id}` | Publik | Detail genre |
| Genres | `POST` | `/api/v1/genres` | JWT | Tambah genre baru |
| Genres | `PUT` | `/api/v1/genres/{id}` | JWT | Ubah genre |
| Genres | `DELETE` | `/api/v1/genres/{id}` | JWT | Hapus genre |
| Titles | `GET` | `/api/v1/titles` | Publik | List film/series (filter `search`, `type`, `genre_id`, `year`, `page`, `limit`) |
| Titles | `GET` | `/api/v1/titles/{id}` | Publik | Detail film/series beserta genre & rata-rata rating |
| Titles | `POST` | `/api/v1/titles` | JWT | Tambah film/series baru |
| Titles | `PUT` | `/api/v1/titles/{id}` | JWT | Ubah film/series |
| Titles | `DELETE` | `/api/v1/titles/{id}` | JWT | Hapus film/series |
| Watchlist | `GET` | `/api/v1/watchlist` | JWT | Daftar watchlist pengguna (filter `status`) |
| Watchlist | `POST` | `/api/v1/watchlist` | JWT | Tambah film/series ke watchlist |
| Watchlist | `GET` | `/api/v1/watchlist/{id}` | JWT | Detail item watchlist |
| Watchlist | `PUT` | `/api/v1/watchlist/{id}` | JWT | Update status tontonan dan progress episode |
| Watchlist | `DELETE` | `/api/v1/watchlist/{id}` | JWT | Hapus item dari watchlist |
| Reviews | `GET` | `/api/v1/titles/{id}/reviews` | Publik | Daftar ulasan untuk sebuah judul |
| Reviews | `POST` | `/api/v1/titles/{id}/reviews` | JWT | Tambah ulasan & rating (1–10) |
| Reviews | `PUT` | `/api/v1/reviews/{id}` | JWT | Ubah ulasan milik sendiri |
| Reviews | `DELETE` | `/api/v1/reviews/{id}` | JWT | Hapus ulasan milik sendiri |
