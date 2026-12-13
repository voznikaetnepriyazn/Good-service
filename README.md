# Good Service

Good service is a part of BuyerApp.

## Overview

This module provides PostgreSQL-based storage operations for managing goods, including:
- Retrieving all goods
- Filtering goods by brand or type
- CRUD operations (Create, Read, Update, Delete)
- Stock availability checks

## PostgreSQL Storage

The storage layer is implemented in `internal/storage/postgresql/postgresql.go`.

### Key Functions

#### GetAllURL
- Retrieves all goods from the database
- Sorted by name in ascending order
- **Fixed**: Added `rows.Err()` check after the `for rows.Next()` loop to properly detect iteration errors

#### GetListOfGoodsByBrand(brandName string)
- Retrieves goods filtered by brand name
- Sorted by name in ascending order
- **Fixed**: Added `rows.Err()` check after the `for rows.Next()` loop

#### GetListOfGoodsByType(goodsType string)
- Retrieves goods filtered by type
- Sorted by name in ascending order
- Already had proper `rows.Err()` error handling

#### GetByIdURL(id uuid.UUID)
- Retrieves a single good by UUID

#### AddURL, UpdateURL, DeleteURL
- CRUD operations for goods

### Error Handling

All storage functions follow a consistent pattern:
- Use `const op = "storage.postgresql.functionName"` for error tracking
- Wrap errors with `fmt.Errorf("%s: %w", op, err)` pattern
- **Check `rows.Err()` after `for rows.Next()` loops** to detect iteration errors
- Properly handle `sql.ErrNoRows` for missing records

### Database Schema

The `goods` table contains:
- `id` (UUID, primary key)
- `name` (text)
- `price` (numeric)
- `brand` (text)
- `type` (text)
- `stock` (integer)
- `images` (text array, stored as TEXT[])

## Development

### Prerequisites

- Go 1.21 or higher
- PostgreSQL database with `goods` table

### Building

```bash
go build ./...
```

## Project Structure

```
Customer/
├── cmd/                  # Entry point
│   └── main.go          # Application bootstrap
├── internal/            # Internal packages
│   ├── config/          # Configuration loading
│   ├── http-server/    # HTTP server and handlers
│   │   └── handlers/   # Route handlers
│   │   |   └── good/ # Customer-related handlers
│   │   └── middleware/   # Middleware
│   ├── lib/            # Library utilities
│   │   ├── logger/     # Logger setup
│   │   ├── api/        # API response helpers
│   │   └── decode/     # JSON decoding
│   │   └── validate/   # JSON validation
│   └── storage/        # Storage interface and implementations
│   |   └── postgresql/ # PostgreSQL storage
│   └── models/         # DTO and db structures
│   |   └── brand/ 
│   |   └── good/ 
│   |   └── type/ 
├── go.mod              # Go module definition
└── go.sum              # Go module checksums
```

## Available Scripts

- `go run cmd/main.go` - Run the service directly
- `go build -o good-service ./cmd/main.go` - Build the binary

## Technologies

- **Go** - Core language
- **Fiber v3** - HTTP framework
- **PostgreSQL** - Relational database
- **pgx** - PostgreSQL driver
- **godotenv** - Environment variable loading
- **cleanenv** - Environment configuration parsing
- **slog** - Standard library logging
- **github.com/go-playground/validator/v10** - Data validation
- **github.com/gofiber/fiber/v3/middleware/cors** - CORS support
- **github.com/rabbitmq/amqp091-go** - Message queue broker