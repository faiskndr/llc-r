# llc-r

Struktur proyek:

```text
llc-r/
├── app/   # Frontend (React + Vite)
└── api/   # Backend REST API (Go net/http + GORM)
```

## Frontend (`app/`)

```bash
cd app
npm install
npm run dev
```

## Backend (`api/`)

REST API menggunakan package bawaan Go (`net/http`) dengan GORM (`gorm.io/gorm`) dan migrasi tabel otomatis (`AutoMigrate`).

### Menjalankan Migrasi Saja

```bash
cd api
go run ./cmd/server -migrate-only
```

### Menjalankan Server REST API

```bash
cd api
go run ./cmd/server
```

Konfigurasi environment variable (opsional):
- `PORT` (default: `8080`)
- `DB_DSN` (default: `llc_r.db`)

Endpoint awal:
- `GET /api/health`
- `GET /api/courses`
- `GET /api/courses/{id}`
- `POST /api/courses`
- `PUT /api/courses/{id}`
- `DELETE /api/courses/{id}`
