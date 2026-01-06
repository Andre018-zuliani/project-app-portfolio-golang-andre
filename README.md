# Portfolio Web Application - Golang

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15+-316192?style=flat&logo=postgresql)](https://www.postgresql.org/)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

Aplikasi web portfolio berbasis Golang dengan arsitektur clean code, RESTful API, dan template rendering. Dibangun untuk memenuhi project requirements Backend Golang Batch 3 - Lumoshive Academy.

## 📋 Deskripsi Project

Aplikasi portfolio web yang menampilkan informasi pribadi, daftar proyek, pengalaman kerja, dan form kontak. Backend menggunakan arsitektur clean code dengan pemisahan layer (handler, service, repository), REST API, database PostgreSQL, validasi input, logging, dan unit testing dengan coverage minimal 50%.

## ✨ Fitur Utama

- 🎨 **Template Rendering** - HTML template dengan layout reusable
- 🔄 **RESTful API** - CRUD operations untuk Projects, Experiences, dan Contacts
- 💾 **Database PostgreSQL** - Persistensi data menggunakan pgx driver
- ✅ **Validasi Input** - Validasi komprehensif menggunakan go-playground/validator
- 📝 **Logging** - Structured logging dengan Zap
- 🧪 **Unit Testing** - Coverage >50% pada layer Service, Repository, dan Handler
- 🏗️ **Clean Architecture** - Pemisahan layer handler → service → repository
- 🎬 **Dynamic Content** - Projects dari database dengan link YouTube Live Demo

## 🛠️ Tech Stack

### Backend

- **Language**: Go 1.21+
- **Web Framework**: Chi Router
- **Database**: PostgreSQL 15+
- **Database Driver**: pgx/v5
- **Validation**: go-playground/validator/v10
- **Logging**: Uber Zap
- **Template**: html/template (Go standard library)

### Dependencies

```go
require (
    github.com/go-chi/chi/v5 v5.0.11
    github.com/go-playground/validator/v10 v10.16.0
    github.com/jackc/pgx/v5 v5.5.1
    go.uber.org/zap v1.26.0
)
```

## 📁 Struktur Project

```
project-app-portfolio-golang-andre/
├── cmd/
│   ├── seed/           # Database seeder
│   └── server/         # Main application entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── data/           # Static data (skills, etc.)
│   ├── dto/            # Data Transfer Objects
│   ├── handler/        # HTTP handlers (API & Web)
│   ├── model/          # Domain models
│   ├── repository/     # Data access layer
│   ├── router/         # Route configuration
│   ├── service/        # Business logic layer
│   └── util/           # Utilities (validator, logger)
├── migrations/         # SQL migration files
├── templates/          # HTML templates
├── tests/              # Integration tests
├── assets/             # Static assets (CSS, JS, images)
└── go.mod
```

## 🚀 Cara Instalasi & Menjalankan

### Prerequisites

- Go 1.21 atau lebih tinggi
- PostgreSQL 15 atau lebih tinggi
- Git

### 1. Clone Repository

```bash
git clone https://github.com/Andre018-zuliani/project-app-portfolio-golang-andre.git
cd project-app-portfolio-golang-andre
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Setup Database

Buat database PostgreSQL:

```sql
CREATE DATABASE portfolio_db;
```

**Opsi A: Restore dari Backup (Rekomendasi)**

```bash
psql -U postgres -d portfolio_db -f backup_portfolio_db.sql
```

**Opsi B: Jalankan Migrations Manual**

```bash
psql -U postgres -d portfolio_db -f migrations/001_init_schema.sql
psql -U postgres -d portfolio_db -f migrations/002_insert_sample_data.sql
```

**Opsi C: Gunakan Seeder**

```bash
go run cmd/seed/main.go
```

### 4. Konfigurasi Environment Variables

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=portfolio_db
export SERVER_PORT=8080
```

Atau di Windows PowerShell:

```powershell
$env:DB_HOST="localhost"
$env:DB_PORT="5432"
$env:DB_USER="postgres"
$env:DB_PASSWORD="postgres"
$env:DB_NAME="portfolio_db"
$env:SERVER_PORT="8080"
```

### 5. Jalankan Aplikasi

```bash
go run cmd/server/main.go
```

Server akan berjalan di `http://localhost:8080`

## 🧪 Testing

### Run All Tests

```bash
go test ./... -v
```

### Coverage Report

```bash
# Generate coverage profile
go test ./... -coverprofile=coverage.out

# View coverage summary
go tool cover -func=coverage.out

# Generate HTML coverage report
go tool cover -html=coverage.out -o coverage.html
```

### Coverage Results

- **Service Layer**: 56.2%
- **Repository Layer**: 83.0%
- **Handler Layer**: 52.3%
- **Utility Layer**: 54.2%
- **Config Layer**: 90.0%

## 📡 API Endpoints

### Projects API

| Method | Endpoint             | Description        |
| ------ | -------------------- | ------------------ |
| GET    | `/api/projects`      | Get all projects   |
| GET    | `/api/projects/{id}` | Get project by ID  |
| POST   | `/api/projects`      | Create new project |
| PUT    | `/api/projects/{id}` | Update project     |
| DELETE | `/api/projects/{id}` | Delete project     |

### Experiences API

| Method | Endpoint                | Description           |
| ------ | ----------------------- | --------------------- |
| GET    | `/api/experiences`      | Get all experiences   |
| GET    | `/api/experiences/{id}` | Get experience by ID  |
| POST   | `/api/experiences`      | Create new experience |
| PUT    | `/api/experiences/{id}` | Update experience     |
| DELETE | `/api/experiences/{id}` | Delete experience     |

### Contacts API

| Method | Endpoint        | Description         |
| ------ | --------------- | ------------------- |
| GET    | `/api/contacts` | Get all contacts    |
| POST   | `/api/contacts` | Submit contact form |

### Web Routes

| Method | Endpoint    | Description   |
| ------ | ----------- | ------------- |
| GET    | `/`         | Homepage      |
| GET    | `/static/*` | Static assets |

## 📝 Contoh Request

### Create Project

```bash
curl -X POST http://localhost:8080/api/projects \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Project",
    "description": "Project description here",
    "tech_stack": "Go, PostgreSQL, React",
    "project_url": "https://github.com/username/project",
    "image_url": "https://example.com/image.png"
  }'
```

### Submit Contact Form

```bash
curl -X POST http://localhost:8080/api/contacts \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "subject": "Hello",
    "message": "This is a test message"
  }'
```

## 🎯 Kepatuhan Requirements

### Ketentuan Utama

- ✅ **Konsep Dasar Golang**: Operator, variabel, function, struct, interface, error handling
- ✅ **Arsitektur Layered**: Repository → Service → Handler pattern
- ✅ **REST API**: Chi router dengan endpoint CRUD lengkap
- ✅ **Database**: PostgreSQL dengan pgx driver
- ✅ **Validasi**: go-playground/validator untuk semua input
- ✅ **Template Rendering**: html/template dengan layout reusable, {{range}}, {{if}}

### Ketentuan Tambahan

- ✅ **API dari Frontend**: Form kontak dan daftar proyek menggunakan API
- ✅ **Unit Testing**: Coverage minimal 50% tercapai
- ✅ **Zap Logging**: Logging di semua layer dengan error tracking

## 🏗️ Clean Architecture

```
┌─────────────┐
│   Handler   │ ← HTTP Request/Response
├─────────────┤
│   Service   │ ← Business Logic
├─────────────┤
│ Repository  │ ← Data Access
├─────────────┤
│  Database   │ ← PostgreSQL
└─────────────┘
```

## 💾 Database Backup & Restore

### File Backup

File `backup_portfolio_db.sql` berisi backup lengkap database portfolio termasuk:

- Schema database (tabel, indexes, constraints)
- Data proyek portfolio
- Data pengalaman kerja
- Struktur tabel contacts

📖 **Untuk panduan lengkap backup & restore, lihat [DATABASE_BACKUP.md](DATABASE_BACKUP.md)**

### Quick Start: Restore Database

```bash
# Buat database baru
createdb -U postgres portfolio_db

# Restore dari backup
psql -U postgres -d portfolio_db -f backup_portfolio_db.sql
```

### Quick Start: Membuat Backup Baru

```bash
# Windows PowerShell
$env:PGPASSWORD="postgres"; & "C:\Program Files\PostgreSQL\18\bin\pg_dump.exe" -U postgres -d portfolio_db -f backup_portfolio_db_new.sql

# Linux/Mac
pg_dump -U postgres -d portfolio_db -f backup_portfolio_db_new.sql
```

## 🔒 Validasi Input

Semua input divalidasi menggunakan struct tags:

```go
type ProjectRequest struct {
    Title       string `json:"title" validate:"required,min=3,max=200"`
    Description string `json:"description" validate:"required,min=10,max=1000"`
    TechStack   string `json:"tech_stack" validate:"required,min=2,max=500"`
    ProjectURL  string `json:"project_url" validate:"omitempty,url"`
    ImageURL    string `json:"image_url" validate:"omitempty,url"`
}
```

## 📊 Database Schema

### Projects Table

```sql
CREATE TABLE projects (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    tech_stack VARCHAR(500) NOT NULL,
    project_url VARCHAR(500),
    image_url VARCHAR(500),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### Experiences Table

```sql
CREATE TABLE experiences (
    id SERIAL PRIMARY KEY,
    company VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);
```

### Contacts Table

```sql
CREATE TABLE contacts (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(100) NOT NULL,
    subject VARCHAR(200) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);
```

## 👤 Author

**Andre Zuliani**

- GitHub: [@Andre018-zuliani](https://github.com/Andre018-zuliani)
- LinkedIn: [Andre Zuliani](https://www.linkedin.com/in/andre-zuliani-6651541b8/)

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🎥 Video Demonstrasi

📹 **Video penjelasan project tersedia!**

Untuk panduan lengkap recording video demonstrasi project ini (durasi 5 menit), lihat [VIDEO_SCRIPT.md](VIDEO_SCRIPT.md)

Script mencakup:

- Penjelasan arsitektur dan tech stack
- Demo web interface (projects, experiences, contact form)
- Demo REST API endpoints (CRUD operations)
- Testing & coverage report
- Requirements compliance checklist

## 🙏 Acknowledgments

- Lumoshive Academy - Backend Golang Batch 3
- Go Community
- Chi Router Team
- PostgreSQL Team

---

**Project Status**: ✅ Complete & Production Ready

**Deadline**: December 23, 2025

**Coverage**: 50%+ on all core layers

**Link Youtube**: https://youtu.be/EQi4pWSKCmA 
