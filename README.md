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
- Products:
  - List: `GET http://localhost:3000/api/products`
  - Detail: `GET http://localhost:3000/api/products/:id`
  - Create: `POST http://localhost:3000/api/products`
  - Update: `PATCH http://localhost:3000/api/products/:id`

## Default Seeded Data

On startup, the following records are created automatically if they don't already exist:

- **Users**: `admin`, `admin2`, `admin3` (password: `admin123`, bcrypt-hashed; status: `active`)
- **Products**: `Table` (`200`, stock `20`), `Chair` (`100`, stock `40`), `Sofa` (`500`, stock `15`), `TV` (`400`, stock `25`), `Bed` (`600`, stock `10`)
