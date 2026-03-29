# System Architecture

## Overview

The Nexora follows a microservices-inspired modular monolith architecture, designed for scalability and maintainability.

## High-Level Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              CLIENT LAYER                                    │
├─────────────────┬─────────────────┬─────────────────┬───────────────────────┤
│   POS Terminal  │  Backoffice Web │  Mobile App     │   Third-Party Apps    │
│   (React PWA)   │  (React SPA)    │  (React Native) │   (API Integration)   │
└────────┬────────┴────────┬────────┴────────┬────────┴──────────┬────────────┘
         │                 │                 │                   │
         └─────────────────┴────────┬────────┴───────────────────┘
                                    │
                           ┌────────▼────────┐
                           │   API Gateway   │
                           │   (Kong/Nginx)  │
                           └────────┬────────┘
                                    │
┌───────────────────────────────────┼───────────────────────────────────────────┐
│                           APPLICATION LAYER                                    │
│  ┌─────────────────────────────────────────────────────────────────────────┐  │
│  │                         Go Backend (Modular Monolith)                   │  │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐           │  │
│  │  │  Auth   │ │ Product │ │  Sales  │ │Purchase │ │Inventory│           │  │
│  │  │ Module  │ │ Module  │ │ Module  │ │ Module  │ │ Module  │           │  │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘           │  │
│  │  ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐           │  │
│  │  │Customer │ │Reporting│ │ Payment │ │  User   │ │ Outlet  │           │  │
│  │  │ Module  │ │ Module  │ │ Module  │ │ Module  │ │ Module  │           │  │
│  │  └─────────┘ └─────────┘ └─────────┘ └─────────┘ └─────────┘           │  │
│  └─────────────────────────────────────────────────────────────────────────┘  │
└───────────────────────────────────┼───────────────────────────────────────────┘
                                    │
┌───────────────────────────────────┼───────────────────────────────────────────┐
│                             DATA LAYER                                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐           │
│  │ PostgreSQL  │  │    Redis    │  │   MinIO     │  │  RabbitMQ   │           │
│  │  (Primary)  │  │   (Cache)   │  │  (Storage)  │  │  (Queue)    │           │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘           │
└───────────────────────────────────────────────────────────────────────────────┘
                                    │
┌───────────────────────────────────┼───────────────────────────────────────────┐
│                          INTEGRATION LAYER                                     │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐           │
│  │  Payment    │  │  E-Invoice  │  │ Marketplace │  │ Accounting  │           │
│  │  Gateway    │  │   Service   │  │  Connector  │  │  Connector  │           │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘           │
└───────────────────────────────────────────────────────────────────────────────┘
```

## Component Details

### 1. Client Layer

| Component | Technology | Purpose |
|-----------|------------|---------|
| POS Terminal | React PWA | Cashier operations, offline capable |
| Backoffice Web | React SPA | Admin dashboard, reporting |
| Mobile App | React Native | Manager oversight, approvals |

### 2. API Gateway

- **Technology**: Kong / Nginx
- **Responsibilities**:
  - Request routing
  - Rate limiting
  - SSL termination
  - Authentication verification
  - Request/response logging

### 3. Application Layer (Go Backend)

#### Module Responsibilities

| Module | Description |
|--------|-------------|
| Auth | JWT authentication, session management, OAuth2 |
| User | User CRUD, role assignment |
| Product | Product catalog, categories, variants, pricing |
| Inventory | Stock levels, movements, alerts |
| Sales | Orders, transactions, refunds |
| Purchase | Supplier orders, receiving goods |
| Customer | Customer profiles, loyalty points |
| Payment | Payment processing, reconciliation |
| Reporting | Analytics, exports, dashboards |
| Outlet | Multi-store management |

### 4. Data Layer

| Component | Purpose | Configuration |
|-----------|---------|---------------|
| PostgreSQL | Primary database | Master-slave replication |
| Redis | Cache & sessions | Cluster mode |
| MinIO | File storage | Distributed mode |
| RabbitMQ | Async messaging | Mirrored queues |

### 5. Integration Layer

| Integration | Purpose |
|-------------|---------|
| Payment Gateway | Midtrans, Xendit, DANA, OVO |
| E-Invoice | Tax reporting compliance |
| Marketplace | Tokopedia, Shopee sync |
| Accounting | Jurnal, Accurate integration |

## Data Flow

### Sales Transaction Flow

```
┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌──────────┐
│   POS    │───▶│   API    │───▶│  Sales   │───▶│ Inventory│───▶│ Database │
│ Terminal │    │ Gateway  │    │  Module  │    │  Module  │    │          │
└──────────┘    └──────────┘    └──────────┘    └──────────┘    └──────────┘
                                      │
                                      ▼
                               ┌──────────┐    ┌──────────┐
                               │ Payment  │───▶│ Gateway  │
                               │  Module  │    │ External │
                               └──────────┘    └──────────┘
                                      │
                                      ▼
                               ┌──────────┐
                               │  Queue   │───▶ Notifications
                               │(RabbitMQ)│───▶ Reports Update
                               └──────────┘───▶ Loyalty Points
```

## Scalability Strategy

### Horizontal Scaling

```
                    ┌─────────────────┐
                    │  Load Balancer  │
                    └────────┬────────┘
           ┌─────────────────┼─────────────────┐
           │                 │                 │
    ┌──────▼──────┐   ┌──────▼──────┐   ┌──────▼──────┐
    │  Go App 1   │   │  Go App 2   │   │  Go App 3   │
    └──────┬──────┘   └──────┬──────┘   └──────┬──────┘
           │                 │                 │
           └─────────────────┼─────────────────┘
                             │
              ┌──────────────┼──────────────┐
              │              │              │
       ┌──────▼──────┐ ┌─────▼─────┐ ┌──────▼──────┐
       │  PG Master  │ │ PG Slave  │ │ Redis Cluster│
       └─────────────┘ └───────────┘ └─────────────┘
```

### Caching Strategy

| Data Type | Cache Duration | Invalidation |
|-----------|----------------|--------------|
| Product catalog | 1 hour | On product update |
| User sessions | 24 hours | On logout |
| Report summaries | 5 minutes | On new transaction |
| Inventory levels | Real-time | Pub/sub |

## Security Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Security Layers                       │
├─────────────────────────────────────────────────────────┤
│  1. WAF (Web Application Firewall)                      │
│  2. DDoS Protection (Cloudflare)                        │
│  3. SSL/TLS Encryption                                  │
│  4. API Gateway Authentication                          │
│  5. JWT Token Validation                                │
│  6. Role-Based Access Control (RBAC)                    │
│  7. Database Encryption at Rest                         │
│  8. Audit Logging                                       │
└─────────────────────────────────────────────────────────┘
```

## Monitoring & Observability

| Tool | Purpose |
|------|---------|
| Prometheus | Metrics collection |
| Grafana | Visualization & dashboards |
| Jaeger | Distributed tracing |
| ELK Stack | Centralized logging |
| PagerDuty | Alerting |

