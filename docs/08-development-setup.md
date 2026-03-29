# Development Setup

## Overview

This guide covers setting up the development environment for Nexora POS System on macOS, Linux, and Windows.

## Prerequisites

### Required Software

| Software | Version | Purpose |
|----------|---------|---------|
| Go | 1.22+ | Backend development |
| Node.js | 20 LTS | Frontend development |
| Docker | 24+ | Containerization |
| Docker Compose | 2.x | Local services |
| PostgreSQL | 16 | Primary database (via Docker) |
| MySQL | 8 | Alternative database (via Docker) |
| Redis | 7 | Cache (via Docker) |
| Git | 2.x | Version control |

### Recommended Tools

| Tool | Purpose |
|------|---------|
| GoLand / VS Code | IDE |
| Postman / Insomnia | API testing |
| DBeaver / pgAdmin | Database management |
| Redis Insight | Redis GUI |

## Installation

### macOS (using Homebrew)

```bash
# Install Homebrew (if not installed)
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Install Go
brew install go

# Install Node.js
brew install node@20

# Install Docker Desktop
brew install --cask docker

# Install additional tools
brew install git

# Verify installations
go version      # go version go1.22.x darwin/arm64
node --version  # v20.x.x
docker --version # Docker version 24.x.x
```

### Linux (Ubuntu/Debian)

```bash
# Update packages
sudo apt update && sudo apt upgrade -y

# Install Go
wget https://go.dev/dl/go1.22.1.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.1.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Install Node.js (via nvm)
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.39.7/install.sh | bash
source ~/.bashrc
nvm install 20
nvm use 20

# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# Install Docker Compose
sudo apt install docker-compose-plugin
```

### Windows (using Chocolatey)

```powershell
# Install Chocolatey (Run as Administrator)
Set-ExecutionPolicy Bypass -Scope Process -Force
iex ((New-Object System.Net.WebClient).DownloadString('https://chocolatey.org/install.ps1'))

# Install Go
choco install golang

# Install Node.js
choco install nodejs-lts

# Install Docker Desktop
choco install docker-desktop

# Install Git
choco install git

# Verify installations (restart terminal first)
go version
node --version
docker --version
```

## Project Setup

### Clone Repository

```bash
# Clone the repository
git clone https://github.com/your-org/nexora.git
cd nexora

# Install Go dependencies
go mod download
go mod tidy
```

### Environment Configuration

```bash
# Copy environment file
cp .env.example .env

# Edit .env with your local settings
nano .env  # or use your preferred editor
```

**.env Configuration:**

```bash
# Application
APP_NAME=nexora
APP_ENV=development
APP_DEBUG=true

# Server
SERVER_HOST=0.0.0.0
SERVER_PORT=8080
SERVER_READ_TIMEOUT=30s
SERVER_WRITE_TIMEOUT=30s

# Database (PostgreSQL - Default)
DB_DRIVER=postgres
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=nexora
DB_SSLMODE=disable
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5m

# Database (MySQL - Alternative)
# DB_DRIVER=mysql
# DB_HOST=localhost
# DB_PORT=3306
# DB_USER=root
# DB_PASSWORD=root
# DB_NAME=nexora
# DB_CHARSET=utf8mb4
# DB_PARSE_TIME=true
# DB_LOC=Local

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONNS=5

# JWT
JWT_SECRET_KEY=your-secret-key-min-32-characters-long-change-in-production
JWT_ACCESS_TOKEN_TTL=15m
JWT_REFRESH_TOKEN_TTL=168h
JWT_ISSUER=nexora

# MinIO/S3 Storage
MINIO_ENDPOINT=localhost:9000
MINIO_ACCESS_KEY=minioadmin
MINIO_SECRET_KEY=minioadmin
MINIO_BUCKET=nexora
MINIO_USE_SSL=false
```

## Start Development Services

### Using Docker Compose

```bash
# Start all infrastructure services
docker compose up -d

# Check services status
docker compose ps

# View logs
docker compose logs -f
```

**docker-compose.yml:**

```yaml
version: '3.9'

services:
  postgres:
    container_name: nexora-postgres
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: nexora
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres -d nexora"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    container_name: nexora-redis
    image: redis:7-alpine
    command: redis-server --appendonly yes
    volumes:
      - redis_data:/data
    ports:
      - "6379:6379"
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  minio:
    container_name: nexora-minio
    image: minio/minio:latest
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: minioadmin
      MINIO_ROOT_PASSWORD: minioadmin
    volumes:
      - minio_data:/data
    ports:
      - "9000:9000"
      - "9001:9001"

volumes:
  postgres_data:
  redis_data:
  minio_data:
```

## Database Setup

### GORM Auto-Migration

Nexora uses **GORM AutoMigrate** for database migrations. This automatically creates and updates database tables based on entity definitions.

### Migration Commands

```bash
# Run migrations (creates/updates tables)
make migrate

# Or using Go directly
go run cmd/migrate/main.go -migrate

# Seed database with initial data
make seed

# Or using Go directly
go run cmd/migrate/main.go -seed

# Fresh migration (DROP ALL + migrate + seed) - Development only!
make migrate-fresh

# Or using Go directly
go run cmd/migrate/main.go -fresh

# Setup database (migrate + seed)
make setup-db
```

### Migration CLI Options

```bash
go run cmd/migrate/main.go [flags]

Flags:
  -migrate       Run database migrations (GORM AutoMigrate)
  -migrate-down  Drop all tables (USE WITH CAUTION!)
  -seed          Seed database with initial data
  -fresh         Drop all, re-migrate, and seed (for development)

Examples:
  go run cmd/migrate/main.go -migrate
  go run cmd/migrate/main.go -migrate -seed
  go run cmd/migrate/main.go -fresh
```

### Seed Data

The seeder creates the following initial data:

#### Permissions (50+ permissions)
- System, Users, Roles, Outlets
- Products, Categories
- Inventory, Stock Movements
- Purchase (Suppliers, PR, PO, GR)
- POS, Sales, Customers
- Finance, Expenses, Cash Management
- Reports

#### Roles (8 system roles)

| Role | Level | Description |
|------|-------|-------------|
| super_admin | 100 | Full system access |
| admin | 90 | Administrative access |
| manager | 70 | Store manager |
| supervisor | 60 | Store supervisor |
| accountant | 50 | Finance access |
| purchasing | 50 | Procurement access |
| inventory_staff | 40 | Inventory management |
| cashier | 30 | POS access only |

#### Default Users

| Email | Password | Role | Outlet |
|-------|----------|------|--------|
| superadmin@nexora.com | password123 | Super Admin | HQ |
| admin@nexora.com | password123 | Admin | HQ |
| cashier@nexora.com | password123 | Cashier | Main Store |

#### Sample Data
- 2 Outlets (HQ, Main Store)
- 5 Categories with subcategories
- 5 Sample products
- 3 Suppliers

## Running the Application

### Start Backend

```bash
# Development mode with hot reload (requires air)
make dev

# Or install air first
go install github.com/air-verse/air@latest
air

# Without hot reload
make run

# Or directly
go run cmd/api/main.go
```

### API Endpoints

Once running, the API is available at:
- **Base URL**: http://localhost:8080
- **API Version**: /api/v1
- **Health Check**: GET /api/v1/health

### Test Login

```bash
# Login as Super Admin
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "superadmin@nexora.com", "password": "password123"}'

# Response includes:
# - access_token
# - refresh_token
# - user info
# - role info
# - menus (for FE navigation)
```

## Makefile Commands

```bash
# Build
make build          # Build the application

# Run
make run            # Run the application
make dev            # Run with hot reload (air)

# Database
make migrate        # Run GORM migrations
make migrate-down   # Drop all tables
make migrate-fresh  # Fresh migration (drop + migrate + seed)
make seed           # Seed database
make setup-db       # Migrate and seed

# Testing
make test           # Run tests
make test-coverage  # Run tests with coverage

# Code Quality
make lint           # Run linter
make fmt            # Format code
make tidy           # Tidy dependencies

# Docker
make docker-build   # Build Docker image
make docker-up      # Start Docker containers
make docker-down    # Stop Docker containers

# Documentation
make swagger        # Generate Swagger docs

# Utilities
make clean          # Clean build artifacts
make install-tools  # Install development tools
make help           # Show all commands
```

## Project Structure

```
nexora/
├── cmd/
│   ├── api/
│   │   └── main.go              # API entry point
│   └── migrate/
│       └── main.go              # Migration CLI
├── config/
│   └── config.go                # Configuration
├── internal/
│   ├── app/
│   │   ├── app.go               # Application bootstrap
│   │   └── routes.go            # Route definitions
│   ├── delivery/http/
│   │   ├── handler/             # HTTP handlers
│   │   ├── middleware/          # Auth, RBAC middleware
│   │   ├── request/             # Request DTOs
│   │   └── response/            # Response DTOs
│   ├── domain/
│   │   ├── entity/              # Domain entities
│   │   └── repository/          # Repository interfaces
│   ├── infrastructure/
│   │   ├── database/
│   │   │   ├── migrations/      # GORM migrations
│   │   │   └── seed/            # Database seeders
│   │   ├── repository/          # Repository implementations
│   │   └── cache/               # Redis cache
│   ├── usecase/                 # Business logic
│   │   ├── auth/
│   │   ├── user/
│   │   ├── product/
│   │   ├── inventory/
│   │   └── purchase/
│   └── pkg/                     # Shared packages
│       ├── jwt/
│       ├── hash/
│       ├── errs/
│       └── logger/
├── .env                         # Environment variables
├── .env.example                 # Environment template
├── go.mod
├── go.sum
└── Makefile
```

## Troubleshooting

### Database Connection Failed

```bash
# Check if PostgreSQL is running
docker compose ps

# Check PostgreSQL logs
docker compose logs postgres

# Test connection
psql -h localhost -U postgres -d nexora
```

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill the process
kill -9 <PID>
```

### Redis Connection Failed

```bash
# Check Redis status
docker compose logs redis

# Test connection
redis-cli ping
```

### Migration Issues

```bash
# Check database tables
psql -h localhost -U postgres -d nexora -c "\dt"

# Fresh start (development only)
make migrate-fresh
```
