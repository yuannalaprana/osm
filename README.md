# Order & Stock Management API

Go REST API built with **Fiber**, **GORM**, and **PostgreSQL**.

## Setup

1. Create the PostgreSQL database:
   ```powershell
   psql -U postgres -c "CREATE DATABASE order_stock_management;"
   ```
2. Copy `.env.example` to `.env` and update your database credentials:
   ```env
   PORT=3000
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=yourpassword
   DB_NAME=order_stock_management
   DB_SSLMODE=disable
   ```

## Run the Server

```powershell
go run main.go
```

GORM `AutoMigrate` and user seeding run automatically on startup.

- Health check: `GET http://localhost:3000/health`
- Get users: `GET http://localhost:3000/api/users`

## Default Seeded Users

On startup, the following users are created automatically if they don't already exist:

- **Usernames**: `admin`, `admin2`, `admin3`
- **Default password**: `admin123` (stored as a bcrypt hash)
- **Status**: `active`
