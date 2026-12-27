# llc-r

Struktur proyek:

```text
llc-r/
├── app/       # Frontend (React + Vite)
├── api/       # Vercel Go Serverless Function entrypoint (/api/*)
├── backend/   # Backend REST API (Go net/http + GORM + SQLite)
├── go.mod     # Root Go module (untuk local & Vercel Go runtime)
└── vercel.json
```

## Frontend (`app/`)

```bash
cd app
npm install
npm run dev
```

## Backend (`backend/`)

REST API menggunakan package bawaan Go (`net/http`) dengan GORM (`gorm.io/gorm`) dan migrasi tabel otomatis (`AutoMigrate`).

### Menjalankan Migrasi Saja

```bash
go run ./backend/cmd/server -migrate-only
```

### Menjalankan Server REST API (Lokal)

```bash
go run ./backend/cmd/server -seed
```

Konfigurasi environment variable (opsional):
- `PORT` (default: `8080`)
- `DB_DSN` (default: `llc_r.db` di lokal, `/tmp/llc_r.db` di Vercel)

Endpoint:
- `GET /api/health`
- `POST /api/auth/login`
- `GET /api/auth/me`
- `POST /api/auth/logout`
- `GET /api/courses`
- `GET /api/courses/{id}`
- `POST /api/courses`
- `PUT /api/courses/{id}`
- `DELETE /api/courses/{id}`

## Deploy ke Vercel

Proyek ini sudah dikonfigurasi di `vercel.json` agar **Frontend (`app/`)** dan **Backend Go Serverless (`/api/*`)** dapat dideploy dalam satu proyek Vercel:

1. Import repository ini di [Vercel](https://vercel.com/new).
2. Biarkan **Root Directory** di root repo (`.`) — `vercel.json` akan otomatis menjalankan `npm --prefix app install` dan `npm --prefix app run build`, lalu melayani output dari `app/dist`.
3. Semua request `/api/*` akan otomatis diarahkan ke Go Serverless Function di `api/index.go` (termasuk auto-migrate & auto-seed).
4. Klik **Deploy**.

> **Catatan Database di Vercel:** Secara default, di lingkungan serverless Vercel SQLite disimpan di `/tmp/llc_r.db` yang bersifat *ephemeral* (akan di-reset saat cold start, lalu otomatis di-migrate dan di-seed ulang). Untuk penyimpanan permanen di produksi, gunakan database eksternal.
