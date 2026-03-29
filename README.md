# Nexora

A comprehensive Point of Sale (POS) + ERP platform, with detailed architecture and backend foundation in Go.

## Current Repository Scope

- Backend API skeleton in Go (`cmd/api`)
- Domain-driven project structure under `internal/`
- Architecture, API, security, and setup documentation under `docs/`
- Docker image build support via `deployments/docker/Dockerfile`

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go 1.22+, Gin, GORM |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Message Queue | RabbitMQ / NATS |
| Storage | MinIO / S3 |
| Containerization | Docker, Kubernetes |
| CI/CD | GitHub Actions |
| Frontend (planned) | React 18, TypeScript, Vite, TailwindCSS |

## Documentation Index

1. [System Architecture](./docs/01-architecture.md)
2. [Database Design & ERD](./docs/02-database-design.md)
3. [API Specification](./docs/03-api-specification.md)
4. [Backend Structure (Go)](./docs/04-backend-structure.md)
5. [Frontend Structure (React)](./docs/05-frontend-structure.md)
6. [Infrastructure & Deployment](./docs/06-infrastructure.md)
7. [Security Guidelines](./docs/07-security.md)
8. [Development Setup](./docs/08-development-setup.md)

## Quick Start (Backend)

```bash
# Clone and setup
cp .env.example .env
make setup    # Installs git hooks and dependencies
make run
```

Then open:
- API health: `http://localhost:8080/health`
- API base path: `http://localhost:8080/v1`

## Development Setup

```bash
# First time setup (installs git hooks for code quality)
make setup
```

This will:
- Configure Git hooks for automatic linting and coverage checks
- Download Go dependencies
- Install development tools

## Code Quality

This project enforces code quality through Git hooks:

| Hook | Trigger | Checks |
|------|---------|--------|
| pre-commit | Before each commit | Linter (golangci-lint) |
| pre-push | Before each push | Linter + Test coverage (min 89%) |

### Manual Checks

```bash
make lint           # Run linter
make test           # Run tests
make test-coverage  # Run tests with coverage report
make coverage-check # Check if coverage meets 89% minimum
make check          # Run all checks (lint + test + coverage)
make fmt            # Format code
```

## Useful Commands

```bash
make build          # Build the application
make test           # Run tests
make lint           # Run linter
make swagger        # Generate API docs
make docker-build   # Build Docker image
```

## Features (Target)

- Multi-outlet management
- Product and inventory management
- Sales and transactions
- Purchase orders
- Customer loyalty program
- Role-based access control
- Real-time reporting and analytics
- Payment gateway integration
- E-invoice support

## License

MIT License
