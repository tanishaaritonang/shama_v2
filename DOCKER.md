# Gin Boilerplate - Docker Setup

Quick start guide untuk menjalankan PostgreSQL dan Redis menggunakan Docker.

## 📋 Prerequisites

- [Docker](https://docs.docker.com/get-docker/) terinstall
- [Go](https://golang.org/dl/) 1.26+ terinstall

## 🚀 Quick Start

### 1. Start Database Services

```bash
make start
```

Ini akan:
- Menjalankan PostgreSQL (port 5432) dan Redis (port 6379) di container
- Otomatis import database schema dari `db/database.sql`
- Wait sampai services ready

### 2. Run Application

```bash
make run
```

App akan berjalan di `http://localhost:9000`

### 3. Test API

```bash
# Register user
curl -X POST http://localhost:9000/v1/user/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:9000/v1/user/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}'
```

## 🛠 Make Commands

| Command | Description |
|---------|-------------|
| `make start` | Start PostgreSQL + Redis containers |
| `make stop` | Stop containers |
| `make restart` | Restart containers |
| `make logs` | View container logs |
| `make clean` | Remove containers + volumes (hapus semua data) |
| `make run` | Jalankan aplikasi Go |
| `make test` | Run tests |
| `make generate_docs` | Generate Swagger docs |

## 📁 File yang Dibuat

| File | Purpose |
|------|---------|
| `docker-compose.yml` | Define PostgreSQL + Redis services |
| `.env` | Environment config (sudah diset ke localhost) |
| `scripts/start-services.sh` | Script untuk start + wait until ready |

## 🔧 Architecture (Opsi 1)

```
[App Go - Lokal]  →  [PostgreSQL - Container]  (localhost:5432)
        ↓
   [Redis - Container]  (localhost:6379)
```

### Kenapa Setup Ini?

- ✅ Database terisolasi, gak install PostgreSQL di mesin lokal
- ✅ App tetap mudah di-debug (hot-reload, debugger, dll)
- ✅ Mudah extend ke full Docker nanti (tinggal tambah service di compose)
- ✅ Data persistent di Docker volume

## 🗄 Database

Schema otomatis di-import saat pertama kali container dibuat:
- Tabel: `user`, `article`
- Triggers: auto `created_at`, `updated_at`
- Foreign key: `article.user_id` → `user.id`

Untuk lihat schema: `db/database.sql`

## 🔑 Default Credentials

Sudah ter-config di `.env`:
- **PostgreSQL**: user=`postgres`, pass=`postgres`, db=`golang_gin_db`
- **Redis**: no password, port `6379`

## 🐛 Troubleshooting

### Port sudah dipakai?

Edit `docker-compose.yml`, ubah port mapping:
```yaml
ports:
  - "5433:5432"  # PostgreSQL di port 5433
  - "6380:6379"  # Redis di port 6380
```

Lalu update `.env`:
```
DB_PORT=5433
REDIS_HOST=127.0.0.1:6380
```

### Container gak mau start?

```bash
# Lihat logs
make logs

# Reset total (hapus semua data!)
make clean
make start
```

### Import ulang database?

```bash
make clean
make start
```

## 📖 API Documentation

Setelah app running, akses Swagger UI:
```
http://localhost:9000/swagger/index.html
```
