# Outstation API

API untuk sistem outstation menggunakan Go, Gin, GORM, dan Swagger.

## Tech Stack

- **Go 1.23** - Programming language
- **Gin** - Web framework
- **GORM** - ORM library
- **SQLite** - Database
- **Swagger** - API documentation

## Prerequisites

- Go 1.23 atau lebih baru
- Git

## Installation

1. Clone repository:
```bash
git clone <repository-url>
cd outstation
```

2. Install dependencies:
```bash
go mod tidy
```

3. Install Swagger CLI (jika belum ada):
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

4. Generate Swagger documentation:
```bash
swag init
```

5. Run aplikasi:
```bash
go run main.go
```


Swagger UI : http://localhost:8080/swagger/index.html
API Base Path : /api/v1


