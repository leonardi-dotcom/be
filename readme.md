# Requirements:

    1. Go version >= 1.25.0
    2. Docker compose >= v2
    3. GNU Make

---

# Installation:

```bash
git clone https://github.com/leonardi-dotcom/be.git
```

# Install dependecies:

```go
go mod tidy
```

# How To Run the BE-Efurniture 🕹:

    1. You can just type in console : make dev
    2. Server will be available at http://localhost:8080

---

# Environment variables:

or just check it :

```bash
cp ./config/.env.example ./config/.env.dev
```

```
# Server
APP_ENV=development
APP_PORT=:8080

# Database
DB_HOST=localhost
DB_PORT=example
DB_USER=example
DB_PASSWORD=example
DB_NAME=efurniture_dev
DB_SSLMODE=disable
```

---

# Available Makefile Commands:

```
make run # Run app tanpa hot reload

make dev # Run app dengan hot reload

make db-up # Start database container

make db-down # Stop database container

```

---

# Project structure 📂:

```
ecommerce-backend/
│
├── cmd/ # Entry point aplikasi
│ └── server/
│ └── main.go
│
├── config/ # File konfigurasi (YAML/JSON/.env)
│ └── config.yaml
│ └── .env.dev
│
├── internal/ # Logic inti (tidak diexpose keluar module)
│ ├── app/ # Inisialisasi app (router, middleware, dsb.)
│ │ └── app.go
│ ├── config/ # Load config pakai Viper
│ │ └── config.go
│ ├── db/ # Database init & migration
│ │ ├── migrate/
│ │ └── db.go
│ ├── product/ # Modul produk
│ │ ├── handler.go # HTTP handler
│ │ ├── service.go # Business logic
│ │ ├── repository.go # DB query (pakai sqlc)
│ │ └── model.go # Struct & DTO
│ ├── cart/ # Modul keranjang
│ ├── order/ # Modul pesanan
│ ├── user/ # Modul user & auth
│ └── middleware/ # Custom middleware
│
├── pkg/ # Library/helper reusable
│ ├── logger/ # Logger (zerolog/zap)
│ ├── utils/ # Helper umum
│ ├── validator/ # Validator request
│ └── response/ # Standard API response
│
├── api/ # OpenAPI/Swagger specs
│ └── openapi.yaml
│
├── migrations/ # SQL migration file
│ ├── 0001_init.up.sql
│ └── 0001_init.down.sql
│
├── tests/ # Unit/integration tests
│
├── .air.toml
├── .gitignore
├── docker-compose.yml
├── go.mod
├── go.sum
├── Makefile
└── README.md

```

---
