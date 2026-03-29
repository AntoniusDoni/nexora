# Backend Structure (Go)

## Overview

The backend is built with Go 1.23 using **Clean Architecture** + **Event-Driven Architecture**, designed for:

- **ERP-Ready**: Modular structure to extend into full ERP
- **Multi-Protocol**: Support both REST API and GraphQL from the same business logic
- **Event-Driven**: Real-time updates via domain events
- **Clean Separation**: No business logic or validation in handlers
- **Testable**: Each layer can be tested independently
- **Maintainable**: Easy to modify and extend

## Tech Stack

| Layer | Technology | Version | Purpose |
|-------|------------|---------|---------|
| **HTTP Framework** | Echo | v4 | REST API routing, middleware |
| **GraphQL** | gqlgen | v0.17 | Type-safe GraphQL *(Phase 2)* |
| **WebSocket** | gorilla/websocket | v1.5 | Real-time updates *(Phase 2)* |
| **ORM** | GORM | v1.25 | Database operations |
| **Database** | PostgreSQL | 16 | Primary database |
| **Cache** | Redis | v9 | Caching, sessions, pub/sub |
| **Message Queue** | RabbitMQ / NATS | | Async event processing |
| **Validation** | go-playground/validator | v10 | Struct validation |
| **Config** | Viper | v1.18 | Configuration management |
| **Logging** | Zap | v1.27 | Structured logging |
| **Auth** | golang-jwt | v5 | JWT authentication |
| **Migration** | golang-migrate | v4 | Database migrations |

## Architecture Layers

```
┌─────────────────────────────────────────────────────────────────────────────────┐
│                              DELIVERY LAYER                                      │
│         (HTTP Handlers, GraphQL Resolvers, gRPC - NO BUSINESS LOGIC)            │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────────┐                  │
│  │   REST Handler  │  │ GraphQL Resolver│  │   gRPC Handler  │                  │
│  │    (Echo)       │  │  (gqlgen)       │  │   (optional)    │                  │
│  └────────┬────────┘  └────────┬────────┘  └────────┬────────┘                  │
│           │                    │                    │                           │
│           └────────────────────┼────────────────────┘                           │
│                                │                                                │
│                    ┌───────────▼───────────┐                                    │
│                    │    DTO / Request      │  (Mapping only, no logic)          │
│                    │    DTO / Response     │                                    │
│                    └───────────┬───────────┘                                    │
└────────────────────────────────┼────────────────────────────────────────────────┘
                                 │
┌────────────────────────────────┼────────────────────────────────────────────────┐
│                         USE CASE LAYER                                          │
│              (Application Business Rules, Orchestration)                        │
│                                │                                                │
│                    ┌───────────▼───────────┐                                    │
│                    │      Use Cases        │                                    │
│                    │  - Input Validation   │                                    │
│                    │  - Business Rules     │                                    │
│                    │  - Orchestration      │                                    │
│                    │  - Transaction Mgmt   │                                    │
│                    └───────────┬───────────┘                                    │
└────────────────────────────────┼────────────────────────────────────────────────┘
                                 │
┌────────────────────────────────┼────────────────────────────────────────────────┐
│                         DOMAIN LAYER                                            │
│              (Enterprise Business Rules, Entities)                              │
│                                │                                                │
│  ┌─────────────┐  ┌────────────▼────────────┐  ┌─────────────┐                 │
│  │  Entities   │  │   Domain Services       │  │ Repository  │                 │
│  │  (Models)   │  │   (Complex Logic)       │  │ Interfaces  │                 │
│  └─────────────┘  └─────────────────────────┘  └──────┬──────┘                 │
└────────────────────────────────────────────────────────┼────────────────────────┘
                                                         │
┌────────────────────────────────────────────────────────┼────────────────────────┐
│                      INFRASTRUCTURE LAYER                                       │
│              (Frameworks, Drivers, External Services)                           │
│                                                        │                        │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─▼───────────┐            │
│  │  PostgreSQL │  │    Redis    │  │   RabbitMQ  │  │ Repository  │            │
│  │   Driver    │  │   Driver    │  │   Driver    │  │   Impl      │            │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────────┘            │
└─────────────────────────────────────────────────────────────────────────────────┘
```

## Key Principles

### 1. Handler = Thin Layer (No Business Logic)

```go
// ❌ BAD - Business logic in handler
func (h *SalesHandler) CreateOrder(c echo.Context) error {
    var req CreateOrderRequest
    c.Bind(&req)
    
    // ❌ Validation in handler
    if req.Items == nil || len(req.Items) == 0 {
        return c.JSON(400, map[string]string{"error": "items required"})
    }
    
    // ❌ Business logic in handler
    subtotal := 0.0
    for _, item := range req.Items {
        subtotal += item.Qty * item.Price
    }
    tax := subtotal * 0.11
    // ... more logic
    return nil
}

// ✅ GOOD - Handler only maps request/response
func (h *SalesHandler) CreateOrder(c echo.Context) error {
    var req request.CreateOrderRequest
    if err := c.Bind(&req); err != nil {
        return err // Echo's HTTPErrorHandler will handle
    }
    
    // Map to use case input
    input := req.ToUseCaseInput()
    input.UserID = getUserID(c)
    input.OutletID = getOutletID(c)
    
    // Call use case (all logic is here)
    result, err := h.salesUseCase.CreateOrder(c.Request().Context(), input)
    if err != nil {
        return err // Centralized error handling
    }
    
    // Map to response
    return c.JSON(http.StatusCreated, response.Success(response.FromSalesOrder(result)))
}
```

### 2. Validation in Use Case Layer

```go
// internal/usecase/sales/sales_usecase.go

func (u *salesUseCase) CreateOrder(ctx context.Context, input CreateOrderInput) (*entity.SalesOrder, error) {
    // ✅ All validation in use case
    if err := u.validator.Validate(input); err != nil {
        return nil, err
    }
    
    // ✅ Business rule validation
    if len(input.Items) == 0 {
        return nil, errs.NewValidationError("items", "at least one item is required")
    }
    
    // ✅ Business logic
    // ... calculate totals, apply discounts, etc.
}
```

### 3. Same Use Case for REST & GraphQL

```go
// REST Handler
func (h *ProductHandler) GetProduct(c *gin.Context) {
    id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
    product, err := h.productUseCase.GetByID(c.Request.Context(), id)
    // ... map to response
}

// GraphQL Resolver
func (r *queryResolver) Product(ctx context.Context, id int64) (*model.Product, error) {
    product, err := r.productUseCase.GetByID(ctx, id)
    // ... map to GraphQL model
}

// Same use case, different delivery mechanisms
```

## Project Structure

```
nexora/
├── cmd/
│   ├── api/
│   │   └── main.go                 # REST API entry point
│   └── graphql/
│       └── main.go                 # GraphQL entry point (Phase 2)
├── config/
│   ├── config.go                   # Configuration struct
│   └── config.yaml                 # Configuration file
├── internal/
│   ├── domain/                     # Enterprise business rules
│   │   ├── entity/
│   │   │   ├── user.go
│   │   │   ├── product.go
│   │   │   ├── sales_order.go
│   │   │   ├── inventory.go
│   │   │   ├── warehouse.go
│   │   │   ├── financial_transaction.go
│   │   │   └── ...
│   │   ├── repository/             # Repository interfaces
│   │   │   ├── user_repository.go
│   │   │   ├── product_repository.go
│   │   │   ├── warehouse_repository.go
│   │   │   └── ...
│   │   ├── service/                # Domain services
│   │   │   ├── inventory_service.go
│   │   │   ├── pricing_service.go
│   │   │   └── tax_service.go
│   │   └── valueobject/            # Value objects
│   │       ├── money.go
│   │       └── quantity.go
│   ├── usecase/                    # Application business rules
│   │   ├── auth/
│   │   │   ├── auth_usecase.go
│   │   │   ├── auth_usecase_test.go
│   │   │   ├── input.go            # Use case input DTOs
│   │   │   └── output.go           # Use case output DTOs
│   │   ├── product/
│   │   │   ├── product_usecase.go
│   │   │   ├── product_usecase_test.go
│   │   │   ├── input.go
│   │   │   └── output.go
│   │   ├── sales/
│   │   │   ├── sales_usecase.go
│   │   │   ├── sales_usecase_test.go
│   │   │   ├── input.go
│   │   │   └── output.go
│   │   ├── inventory/
│   │   │   ├── inventory_usecase.go
│   │   │   └── input.go
│   │   ├── warehouse/
│   │   │   ├── warehouse_usecase.go
│   │   │   └── input.go
│   │   ├── customer/
│   │   │   ├── customer_usecase.go
│   │   │   └── input.go
│   │   ├── finance/
│   │   │   ├── journal_usecase.go
│   │   │   ├── expense_usecase.go
│   │   │   └── cash_session_usecase.go
│   │   └── report/
│   │       └── report_usecase.go
│   ├── delivery/                   # Interface adapters
│   │   ├── http/                   # REST API
│   │   │   ├── handler/            # Thin handlers (NO BUSINESS LOGIC)
│   │   │   │   ├── auth_handler.go
│   │   │   │   ├── product_handler.go
│   │   │   │   ├── sales_handler.go
│   │   │   │   ├── inventory_handler.go
│   │   │   │   ├── warehouse_handler.go
│   │   │   │   ├── customer_handler.go
│   │   │   │   ├── finance_handler.go
│   │   │   │   ├── report_handler.go
│   │   │   │   └── ...
│   │   │   ├── middleware/
│   │   │   │   ├── auth_middleware.go
│   │   │   │   ├── cors_middleware.go
│   │   │   │   ├── logger_middleware.go
│   │   │   │   └── rate_limit_middleware.go
│   │   │   ├── dto/                # Request/Response DTOs
│   │   │   │   ├── request/
│   │   │   │   │   ├── auth_request.go
│   │   │   │   │   ├── product_request.go
│   │   │   │   │   └── ...
│   │   │   │   └── response/
│   │   │   │       ├── response.go
│   │   │   │       ├── product_response.go
│   │   │   │       └── error.go
│   │   │   └── router.go
│   │   ├── graphql/                # GraphQL API (Phase 2)
│   │   │   ├── resolver/
│   │   │   │   ├── resolver.go
│   │   │   │   ├── product.resolvers.go
│   │   │   │   └── sales.resolvers.go
│   │   │   ├── model/              # GraphQL models
│   │   │   ├── schema/             # GraphQL schema files
│   │   │   │   ├── schema.graphqls
│   │   │   │   ├── product.graphqls
│   │   │   │   └── sales.graphqls
│   │   │   └── generated/          # gqlgen generated code
│   │   └── grpc/                   # gRPC handlers (Phase 2)
│   ├── infrastructure/             # Frameworks & drivers
│   │   ├── database/
│   │   │   ├── postgres.go
│   │   │   ├── transaction_manager.go
│   │   │   └── migrations/
│   │   │       ├── 000001_init_schema.up.sql
│   │   │       ├── 000001_init_schema.down.sql
│   │   │       └── ...
│   │   ├── cache/
│   │   │   └── redis.go
│   │   ├── storage/
│   │   │   └── minio.go
│   │   ├── broker/                 # Message broker implementations
│   │   │   ├── rabbitmq.go         # RabbitMQ implementation
│   │   │   ├── kafka.go            # Kafka implementation
│   │   │   └── nats.go             # NATS implementation
│   │   ├── worker/
│   │   │   └── outbox_worker.go    # Outbox pattern worker
│   │   └── repository/             # Repository implementations
│   │       ├── user_repository_impl.go
│   │       ├── product_repository_impl.go
│   │       ├── event_repository_impl.go
│   │       └── ...
│   └── pkg/                        # Shared utilities
│       ├── broker/                 # Broker abstraction (interfaces)
│       │   ├── broker.go           # Broker interface
│       │   ├── config.go           # Broker configs
│       │   └── factory.go          # Broker factory
│       ├── event/                  # Event handling
│       │   └── publisher.go        # Event publisher (uses broker)
│       ├── logger/
│       │   └── logger.go
│       ├── validator/
│       │   └── validator.go
│       ├── jwt/
│       │   └── jwt.go
│       ├── hash/
│       │   └── bcrypt.go
│       ├── errs/                   # Custom errors
│       │   ├── errors.go
│       │   └── codes.go
│       └── utils/
│           ├── pagination.go
│           └── context.go
├── api/
│   ├── openapi.yaml                # OpenAPI specification
│   └── docs/                       # Swagger docs
├── scripts/
│   ├── migrate.sh
│   └── seed.sh
├── deployments/
│   ├── docker/
│   │   └── Dockerfile
│   └── k8s/
│       ├── deployment.yaml
│       └── service.yaml
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Core Components

### 1. Entity (Domain Models)

```go
// internal/domain/entity/user.go
package entity

import (
    "time"
)

type User struct {
    ID              int64      `json:"id"`
    FullName        string     `json:"full_name"`
    Email           string     `json:"email"`
    Phone           string     `json:"phone"`
    PasswordHash    string     `json:"-"`
    Status          UserStatus `json:"status"`
    IsEmailVerified bool       `json:"is_email_verified"`
    AvatarURL       string     `json:"avatar_url,omitempty"`
    LastLoginAt     *time.Time `json:"last_login_at"`
    PasswordChangedAt *time.Time `json:"password_changed_at,omitempty"`
    CreatedAt       time.Time  `json:"created_at"`
    UpdatedAt       *time.Time `json:"updated_at"`
    DeletedAt       *time.Time `json:"-"`

    // Relations (Multi-Role Support)
    UserRoles   []UserRole   `json:"user_roles,omitempty"`
    UserOutlets []UserOutlet `json:"user_outlets,omitempty"`
}

type UserStatus string

const (
    UserStatusActive    UserStatus = "active"
    UserStatusInactive  UserStatus = "inactive"
    UserStatusSuspended UserStatus = "suspended"
    UserStatusPending   UserStatus = "pending"
)

// UserRole represents multi-role assignment per outlet
type UserRole struct {
    ID         int64      `json:"id"`
    UserID     int64      `json:"user_id"`
    RoleID     int64      `json:"role_id"`
    OutletID   *int64     `json:"outlet_id"` // nil = global role
    IsPrimary  bool       `json:"is_primary"`
    AssignedAt time.Time  `json:"assigned_at"`
    ExpiresAt  *time.Time `json:"expires_at,omitempty"`
    AssignedBy *int64     `json:"assigned_by,omitempty"`

    // Relations
    Role   *Role   `json:"role,omitempty"`
    Outlet *Outlet `json:"outlet,omitempty"`
}

// UserOutlet represents user's access to outlets
type UserOutlet struct {
    ID         int64     `json:"id"`
    UserID     int64     `json:"user_id"`
    OutletID   int64     `json:"outlet_id"`
    IsPrimary  bool      `json:"is_primary"`
    AssignedAt time.Time `json:"assigned_at"`

    // Relations
    Outlet *Outlet `json:"outlet,omitempty"`
}

// Role entity
type Role struct {
    ID          int64      `json:"id"`
    Name        string     `json:"name"`
    Description string     `json:"description"`
    Level       int        `json:"level"` // Hierarchy level (higher = more access)
    IsSystem    bool       `json:"is_system"`
    IsActive    bool       `json:"is_active"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   *time.Time `json:"updated_at"`

    // Relations
    Permissions []Permission `json:"permissions,omitempty"`
}

// Permission entity
type Permission struct {
    ID          int64     `json:"id"`
    Module      string    `json:"module"`   // pos, inventory, finance, etc.
    Resource    string    `json:"resource"` // products, orders, etc.
    Action      string    `json:"action"`   // create, read, update, delete, etc.
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
}

// Helper methods for User
func (u *User) GetPermissionsForOutlet(outletID int64) map[string][]string {
    permissions := make(map[string][]string)
    
    for _, ur := range u.UserRoles {
        // Check if role applies to this outlet (or is global)
        if ur.OutletID == nil || *ur.OutletID == outletID {
            // Check if role is not expired
            if ur.ExpiresAt != nil && ur.ExpiresAt.Before(time.Now()) {
                continue
            }
            
            if ur.Role != nil {
                for _, p := range ur.Role.Permissions {
                    key := p.Resource
                    permissions[key] = append(permissions[key], p.Action)
                }
            }
        }
    }
    
    return permissions
}

func (u *User) HasPermission(outletID int64, resource, action string) bool {
    perms := u.GetPermissionsForOutlet(outletID)
    actions, ok := perms[resource]
    if !ok {
        return false
    }
    
    for _, a := range actions {
        if a == action || a == "*" {
            return true
        }
    }
    return false
}
```

```go
// internal/domain/entity/sales_order.go
package entity

import (
    "time"
)

type SalesOrder struct {
    ID            int64                `json:"id"`
    OutletID      int64                `json:"outlet_id"`
    UserID        int64                `json:"user_id"`
    CustomerID    *int64               `json:"customer_id"`
    OrderNo       string               `json:"order_no"`
    OrderType     string               `json:"order_type"`
    Status        string               `json:"status"`
    OrderTime     time.Time            `json:"order_time"`
    Subtotal      float64              `json:"subtotal"`
    DiscountTotal float64              `json:"discount_total"`
    TaxTotal      float64              `json:"tax_total"`
    ServiceCharge float64              `json:"service_charge"`
    GrandTotal    float64              `json:"grand_total"`
    AmountPaid    float64              `json:"amount_paid"`
    ChangeAmount  float64              `json:"change_amount"`
    Notes         string               `json:"notes"`
    Metadata      map[string]any       `json:"metadata"`
    CreatedAt     time.Time            `json:"created_at"`
    UpdatedAt     *time.Time           `json:"updated_at"`

    // Relations
    Outlet    *Outlet           `json:"outlet,omitempty"`
    User      *User             `json:"user,omitempty"`
    Customer  *Customer         `json:"customer,omitempty"`
    Items     []SalesOrderItem  `json:"items,omitempty"`
    Payments  []Payment         `json:"payments,omitempty"`
    Discounts []SalesOrderDiscount `json:"discounts,omitempty"`
}

type OrderStatus string

const (
    OrderStatusPending   OrderStatus = "pending"
    OrderStatusCompleted OrderStatus = "completed"
    OrderStatusVoid      OrderStatus = "void"
    OrderStatusRefunded  OrderStatus = "refunded"
)
```

```go
// internal/domain/entity/event.go
package entity

import (
    "time"
    "github.com/google/uuid"
)

// DomainEvent represents a domain event for event-driven architecture
type DomainEvent struct {
    ID            int64          `json:"id"`
    EventID       uuid.UUID      `json:"event_id"`
    EventType     string         `json:"event_type"`     // order.created, inventory.updated
    AggregateType string         `json:"aggregate_type"` // sales_order, product, inventory
    AggregateID   int64          `json:"aggregate_id"`
    Version       int            `json:"version"`
    Payload       map[string]any `json:"payload"`
    Metadata      EventMetadata  `json:"metadata"`
    OccurredAt    time.Time      `json:"occurred_at"`
    CreatedAt     time.Time      `json:"created_at"`
}

type EventMetadata struct {
    UserID        int64  `json:"user_id"`
    OutletID      int64  `json:"outlet_id"`
    IPAddress     string `json:"ip_address,omitempty"`
    CorrelationID string `json:"correlation_id,omitempty"`
}

// EventOutbox for transactional outbox pattern
type EventOutbox struct {
    ID           int64      `json:"id"`
    EventID      int64      `json:"event_id"`
    EventType    string     `json:"event_type"`
    Destination  string     `json:"destination"` // queue/topic name
    Status       string     `json:"status"`      // pending, sent, failed
    RetryCount   int        `json:"retry_count"`
    ScheduledAt  time.Time  `json:"scheduled_at"`
    SentAt       *time.Time `json:"sent_at,omitempty"`
    ErrorMessage string     `json:"error_message,omitempty"`
    CreatedAt    time.Time  `json:"created_at"`
}

// EventSubscription defines who listens to which events
type EventSubscription struct {
    ID          int64          `json:"id"`
    EventType   string         `json:"event_type"`   // Pattern: 'order.*' or 'order.created'
    HandlerName string         `json:"handler_name"` // Handler identifier
    Endpoint    string         `json:"endpoint"`     // Webhook URL or queue name
    Protocol    string         `json:"protocol"`     // internal, webhook, queue
    IsActive    bool           `json:"is_active"`
    Config      map[string]any `json:"config,omitempty"`
    CreatedAt   time.Time      `json:"created_at"`
    UpdatedAt   *time.Time     `json:"updated_at"`
}

// Event types constants
const (
    // Sales events
    EventOrderCreated   = "order.created"
    EventOrderCompleted = "order.completed"
    EventOrderVoided    = "order.voided"
    EventOrderRefunded  = "order.refunded"

    // Inventory events
    EventInventoryUpdated       = "inventory.updated"
    EventInventoryLowStock      = "inventory.low_stock"
    EventInventoryTransferReq   = "inventory.transfer.requested"
    EventInventoryTransferDone  = "inventory.transfer.completed"
    EventStockReceived          = "stock.received"

    // Finance events
    EventPaymentReceived   = "payment.received"
    EventPaymentRefunded   = "payment.refunded"
    EventExpenseSubmitted  = "expense.submitted"
    EventExpenseApproved   = "expense.approved"
    EventCashSessionOpened = "cash_session.opened"
    EventCashSessionClosed = "cash_session.closed"

    // Customer events
    EventCustomerRegistered = "customer.registered"
    EventCustomerPointsEarned = "customer.points_earned"
    EventCustomerTierChanged  = "customer.tier_changed"
)

// Outbox status constants
const (
    OutboxStatusPending = "pending"
    OutboxStatusSent    = "sent"
    OutboxStatusFailed  = "failed"
)
```

### 2. Repository Interface

```go
// internal/domain/repository/product_repository.go
package repository

import (
    "context"
    "github.com/your-org/nexora/internal/domain/entity"
)

type ProductRepository interface {
    Create(ctx context.Context, product *entity.Product) error
    GetByID(ctx context.Context, id int64) (*entity.Product, error)
    GetBySKU(ctx context.Context, sku string) (*entity.Product, error)
    GetByBarcode(ctx context.Context, barcode string) (*entity.Product, error)
    List(ctx context.Context, filter ProductFilter) ([]entity.Product, int64, error)
    Update(ctx context.Context, product *entity.Product) error
    Delete(ctx context.Context, id int64) error
}

type ProductFilter struct {
    Search     string
    CategoryID *int64
    IsActive   *bool
    Page       int
    PerPage    int
    SortBy     string
    SortOrder  string
}
```

```go
// internal/domain/repository/transaction_manager.go
package repository

import "context"

// TransactionManager handles database transactions
type TransactionManager interface {
    // WithTransaction executes fn within a transaction
    // If fn returns an error, the transaction is rolled back
    // If fn returns nil, the transaction is committed
    WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
```

```go
// internal/domain/repository/event_repository.go
package repository

import (
    "context"
    "github.com/your-org/nexora/internal/domain/entity"
)

// EventRepository handles domain events persistence
type EventRepository interface {
    // SaveEvent stores a domain event
    SaveEvent(ctx context.Context, event *entity.DomainEvent) error
    
    // SaveEventWithOutbox stores event and creates outbox entry (same transaction)
    SaveEventWithOutbox(ctx context.Context, event *entity.DomainEvent, destination string) error
    
    // GetPendingOutbox retrieves pending outbox entries for processing
    GetPendingOutbox(ctx context.Context, limit int) ([]entity.EventOutbox, error)
    
    // MarkOutboxSent marks an outbox entry as sent
    MarkOutboxSent(ctx context.Context, id int64) error
    
    // MarkOutboxFailed marks an outbox entry as failed with error message
    MarkOutboxFailed(ctx context.Context, id int64, errMsg string) error
    
    // IncrementOutboxRetry increments retry count
    IncrementOutboxRetry(ctx context.Context, id int64) error
}
```

```go
// internal/domain/repository/user_repository.go
package repository

import (
    "context"
    "github.com/your-org/nexora/internal/domain/entity"
)

type UserRepository interface {
    Create(ctx context.Context, user *entity.User) error
    GetByID(ctx context.Context, id int64) (*entity.User, error)
    GetByEmail(ctx context.Context, email string) (*entity.User, error)
    GetWithRoles(ctx context.Context, id int64) (*entity.User, error)
    GetWithRolesForOutlet(ctx context.Context, id int64, outletID int64) (*entity.User, error)
    List(ctx context.Context, filter UserFilter) ([]entity.User, int64, error)
    Update(ctx context.Context, user *entity.User) error
    Delete(ctx context.Context, id int64) error
    
    // Role management
    AssignRole(ctx context.Context, userRole *entity.UserRole) error
    RemoveRole(ctx context.Context, userID, roleID int64, outletID *int64) error
    GetUserRoles(ctx context.Context, userID int64) ([]entity.UserRole, error)
}

type UserFilter struct {
    Search   string
    Status   *entity.UserStatus
    OutletID *int64
    RoleID   *int64
    Page     int
    PerPage  int
}
```

### 3. Use Case (Business Logic)

#### Auth Use Case

```go
// internal/usecase/auth/auth_usecase.go
package auth

import (
    "context"
    "time"

    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/domain/repository"
    "github.com/your-org/nexora/internal/pkg/errs"
    "github.com/your-org/nexora/internal/pkg/hash"
    "github.com/your-org/nexora/internal/pkg/jwt"
)

type AuthUseCase interface {
    Login(ctx context.Context, input LoginInput) (*LoginOutput, error)
    RefreshToken(ctx context.Context, refreshToken string) (*TokenOutput, error)
    Logout(ctx context.Context, userID int64, accessToken string) error
    SwitchOutlet(ctx context.Context, userID int64, outletID int64) (*TokenOutput, error)
    GetCurrentUser(ctx context.Context, userID int64) (*entity.User, error)
}

type authUseCase struct {
    userRepo    repository.UserRepository
    sessionRepo repository.SessionRepository
    jwtService  jwt.JWTService
}

func NewAuthUseCase(
    userRepo repository.UserRepository,
    sessionRepo repository.SessionRepository,
    jwtService jwt.JWTService,
) AuthUseCase {
    return &authUseCase{
        userRepo:    userRepo,
        sessionRepo: sessionRepo,
        jwtService:  jwtService,
    }
}

func (u *authUseCase) Login(ctx context.Context, input LoginInput) (*LoginOutput, error) {
    // 1. Find user by email
    user, err := u.userRepo.GetByEmail(ctx, input.Email)
    if err != nil {
        return nil, errs.NewUnauthorizedError("Invalid email or password")
    }

    // 2. Check user status
    if user.Status != entity.UserStatusActive {
        return nil, errs.NewUnauthorizedError("Account is not active")
    }

    // 3. Verify password
    if !hash.CheckPassword(input.Password, user.PasswordHash) {
        return nil, errs.NewUnauthorizedError("Invalid email or password")
    }

    // 4. Load user roles
    user, err = u.userRepo.GetWithRoles(ctx, user.ID)
    if err != nil {
        return nil, err
    }

    // 5. Determine primary outlet
    primaryOutletID := getPrimaryOutletID(user)
    if primaryOutletID == 0 {
        return nil, errs.NewUnauthorizedError("User has no outlet assigned")
    }

    // 6. Generate tokens
    accessToken, err := u.jwtService.GenerateAccessToken(user, primaryOutletID)
    if err != nil {
        return nil, err
    }

    refreshToken, err := u.jwtService.GenerateRefreshToken(user.ID)
    if err != nil {
        return nil, err
    }

    // 7. Save session
    session := &entity.UserSession{
        UserID:       user.ID,
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        IPAddress:    input.IPAddress,
        UserAgent:    input.UserAgent,
        ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
    }
    if err := u.sessionRepo.Create(ctx, session); err != nil {
        return nil, err
    }

    // 8. Update last login
    user.LastLoginAt = &time.Time{}
    *user.LastLoginAt = time.Now()
    _ = u.userRepo.Update(ctx, user)

    return &LoginOutput{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        TokenType:    "Bearer",
        ExpiresIn:    3600, // 1 hour in seconds
        User:         user,
    }, nil
}

func (u *authUseCase) SwitchOutlet(ctx context.Context, userID int64, outletID int64) (*TokenOutput, error) {
    // 1. Get user with roles
    user, err := u.userRepo.GetWithRoles(ctx, userID)
    if err != nil {
        return nil, err
    }

    // 2. Verify user has access to the outlet
    hasAccess := false
    for _, ur := range user.UserRoles {
        if ur.OutletID != nil && *ur.OutletID == outletID {
            hasAccess = true
            break
        }
    }
    if !hasAccess {
        return nil, errs.NewForbiddenError("No access to this outlet")
    }

    // 3. Generate new access token with new outlet
    accessToken, err := u.jwtService.GenerateAccessToken(user, outletID)
    if err != nil {
        return nil, err
    }

    return &TokenOutput{
        AccessToken: accessToken,
        TokenType:   "Bearer",
        ExpiresIn:   3600,
    }, nil
}

func getPrimaryOutletID(user *entity.User) int64 {
    // First, try to find primary outlet from user_outlets
    for _, uo := range user.UserOutlets {
        if uo.IsPrimary {
            return uo.OutletID
        }
    }
    // Fallback to first outlet from roles
    for _, ur := range user.UserRoles {
        if ur.OutletID != nil {
            return *ur.OutletID
        }
    }
    return 0
}
```

```go
// internal/usecase/auth/input.go
package auth

type LoginInput struct {
    Email     string `json:"email" validate:"required,email"`
    Password  string `json:"password" validate:"required,min=8"`
    IPAddress string `json:"-"`
    UserAgent string `json:"-"`
}

type RefreshTokenInput struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}
```

```go
// internal/usecase/auth/output.go
package auth

import "github.com/your-org/nexora/internal/domain/entity"

type LoginOutput struct {
    AccessToken  string       `json:"access_token"`
    RefreshToken string       `json:"refresh_token"`
    TokenType    string       `json:"token_type"`
    ExpiresIn    int          `json:"expires_in"`
    User         *entity.User `json:"user"`
}

type TokenOutput struct {
    AccessToken string `json:"access_token"`
    TokenType   string `json:"token_type"`
    ExpiresIn   int    `json:"expires_in"`
}
```

#### Sales Use Case

```go
// internal/usecase/sales/sales_usecase.go
package sales

import (
    "context"
    "fmt"
    "time"

    "github.com/google/uuid"
    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/domain/repository"
    "github.com/your-org/nexora/internal/pkg/event"
)

type SalesUseCase interface {
    CreateOrder(ctx context.Context, input CreateOrderInput) (*entity.SalesOrder, error)
    GetOrder(ctx context.Context, id int64) (*entity.SalesOrder, error)
    ListOrders(ctx context.Context, filter OrderFilter) ([]entity.SalesOrder, int64, error)
    VoidOrder(ctx context.Context, id int64, reason string) error
    RefundOrder(ctx context.Context, id int64, input RefundInput) error
}

type salesUseCase struct {
    salesRepo      repository.SalesOrderRepository
    productRepo    repository.ProductRepository
    inventoryRepo  repository.InventoryRepository
    customerRepo   repository.CustomerRepository
    eventRepo      repository.EventRepository
    txManager      repository.TransactionManager
    eventPublisher event.Publisher
}

func NewSalesUseCase(
    salesRepo repository.SalesOrderRepository,
    productRepo repository.ProductRepository,
    inventoryRepo repository.InventoryRepository,
    customerRepo repository.CustomerRepository,
    eventRepo repository.EventRepository,
    txManager repository.TransactionManager,
    eventPublisher event.Publisher,
) SalesUseCase {
    return &salesUseCase{
        salesRepo:      salesRepo,
        productRepo:    productRepo,
        inventoryRepo:  inventoryRepo,
        customerRepo:   customerRepo,
        eventRepo:      eventRepo,
        txManager:      txManager,
        eventPublisher: eventPublisher,
    }
}

func (u *salesUseCase) CreateOrder(ctx context.Context, input CreateOrderInput) (*entity.SalesOrder, error) {
    var order *entity.SalesOrder

    // Use transaction for atomicity
    err := u.txManager.WithTransaction(ctx, func(ctx context.Context) error {
        // 1. Validate products and calculate totals
        subtotal := 0.0
        items := make([]entity.SalesOrderItem, 0, len(input.Items))

        for _, item := range input.Items {
            product, err := u.productRepo.GetByID(ctx, item.ProductID)
            if err != nil {
                return fmt.Errorf("product %d not found", item.ProductID)
            }

            lineTotal := item.Qty * item.UnitPrice - item.DiscountAmount
            subtotal += lineTotal

            items = append(items, entity.SalesOrderItem{
                ProductID:      item.ProductID,
                VariantID:      item.VariantID,
                ProductName:    product.Name,
                Qty:            item.Qty,
                UnitPrice:      item.UnitPrice,
                DiscountAmount: item.DiscountAmount,
                LineTotal:      lineTotal,
                Notes:          item.Notes,
            })
        }

        // 2. Calculate discounts
        discountTotal := 0.0
        for _, d := range input.Discounts {
            discountTotal += d.DiscountAmount
        }

        // 3. Calculate tax (11% PPN)
        taxableAmount := subtotal - discountTotal
        taxTotal := taxableAmount * 0.11

        // 4. Generate order number
        orderNo := generateOrderNumber(input.OutletID)

        // 5. Create order
        order = &entity.SalesOrder{
            OutletID:      input.OutletID,
            UserID:        input.UserID,
            CustomerID:    input.CustomerID,
            OrderNo:       orderNo,
            OrderType:     input.OrderType,
            Status:        string(entity.OrderStatusCompleted),
            OrderTime:     time.Now(),
            Subtotal:      subtotal,
            DiscountTotal: discountTotal,
            TaxTotal:      taxTotal,
            GrandTotal:    taxableAmount + taxTotal,
            AmountPaid:    input.AmountPaid,
            ChangeAmount:  input.AmountPaid - (taxableAmount + taxTotal),
            Items:         items,
        }

        if err := u.salesRepo.Create(ctx, order); err != nil {
            return err
        }

        // 6. Deduct inventory
        for _, item := range items {
            if err := u.inventoryRepo.DeductStock(ctx, input.OutletID, item.ProductID, item.Qty, "OUT_SALE", order.ID); err != nil {
                return err
            }
        }

        // 7. Add loyalty points
        if input.CustomerID != nil {
            points := int(order.GrandTotal / 10000) // 1 point per 10,000
            if err := u.customerRepo.AddLoyaltyPoints(ctx, *input.CustomerID, points); err != nil {
                return err
            }
        }

        // 8. Create domain event (Transactional Outbox Pattern)
        domainEvent := &entity.DomainEvent{
            EventID:       uuid.New(),
            EventType:     entity.EventOrderCreated,
            AggregateType: "sales_order",
            AggregateID:   order.ID,
            Version:       1,
            Payload: map[string]any{
                "order_no":    order.OrderNo,
                "outlet_id":   order.OutletID,
                "customer_id": order.CustomerID,
                "grand_total": order.GrandTotal,
                "items":       order.Items,
            },
            Metadata: entity.EventMetadata{
                UserID:        input.UserID,
                OutletID:      input.OutletID,
                CorrelationID: getCorrelationID(ctx),
            },
            OccurredAt: time.Now(),
        }

        // Save event + outbox in same transaction
        if err := u.eventRepo.SaveEventWithOutbox(ctx, domainEvent, "sales.events"); err != nil {
            return err
        }

        return nil
    })

    if err != nil {
        return nil, err
    }

    return order, nil
}

// generateOrderNumber generates unique order number
// Format: {OUTLET_CODE}-{YYYYMMDD}-{SEQUENCE}
func generateOrderNumber(outletID int64) string {
    // Implementation: fetch outlet code, get daily sequence from Redis/DB
    return fmt.Sprintf("OUT%d-%s-%05d", outletID, time.Now().Format("20060102"), 1)
}

// getCorrelationID extracts correlation ID from context for tracing
func getCorrelationID(ctx context.Context) string {
    if id, ok := ctx.Value("correlation_id").(string); ok {
        return id
    }
    return uuid.New().String()
}
```

### 4. HTTP Handler (Echo)

```go
// internal/delivery/http/handler/sales_handler.go
package handler

import (
    "net/http"
    "strconv"

    "github.com/labstack/echo/v4"
    "github.com/your-org/nexora/internal/delivery/http/dto/request"
    "github.com/your-org/nexora/internal/delivery/http/dto/response"
    "github.com/your-org/nexora/internal/usecase/sales"
)

type SalesHandler struct {
    salesUseCase sales.SalesUseCase
}

func NewSalesHandler(salesUseCase sales.SalesUseCase) *SalesHandler {
    return &SalesHandler{salesUseCase: salesUseCase}
}

// CreateOrder godoc
// @Summary Create new sales order
// @Tags Sales
// @Accept json
// @Produce json
// @Param request body request.CreateOrderRequest true "Order data"
// @Success 201 {object} response.Response{data=response.SalesOrderResponse}
// @Failure 400 {object} response.ErrorResponse
// @Router /v1/sales/orders [post]
func (h *SalesHandler) CreateOrder(c echo.Context) error {
    var req request.CreateOrderRequest
    if err := c.Bind(&req); err != nil {
        return err
    }
    if err := c.Validate(&req); err != nil {
        return err
    }

    // Get user from context (set by auth middleware)
    userID := getUserID(c)
    outletID := getOutletID(c)

    input := sales.CreateOrderInput{
        OutletID:   outletID,
        UserID:     userID,
        CustomerID: req.CustomerID,
        OrderType:  req.OrderType,
        Items:      req.ToItemsInput(),
        Discounts:  req.ToDiscountsInput(),
        Payments:   req.ToPaymentsInput(),
        AmountPaid: req.CalculateTotalPayment(),
    }

    order, err := h.salesUseCase.CreateOrder(c.Request().Context(), input)
    if err != nil {
        return err // Handled by HTTPErrorHandler
    }

    return c.JSON(http.StatusCreated, response.Success(response.FromSalesOrder(order)))
}

// GetOrder godoc
// @Summary Get order by ID
// @Tags Sales
// @Produce json
// @Param id path int true "Order ID"
// @Success 200 {object} response.Response{data=response.SalesOrderResponse}
// @Failure 404 {object} response.ErrorResponse
// @Router /v1/sales/orders/{id} [get]
func (h *SalesHandler) GetOrder(c echo.Context) error {
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        return echo.NewHTTPError(http.StatusBadRequest, "Invalid order ID")
    }

    order, err := h.salesUseCase.GetOrder(c.Request().Context(), id)
    if err != nil {
        return err
    }

    return c.JSON(http.StatusOK, response.Success(order))
}

func (h *SalesHandler) ListOrders(c echo.Context) error {
    filter := sales.OrderFilter{
        OutletID:  getOutletID(c),
        Status:    c.QueryParam("status"),
        StartDate: c.QueryParam("start_date"),
        EndDate:   c.QueryParam("end_date"),
        Page:      getPageParam(c),
        PerPage:   getPerPageParam(c),
    }

    orders, total, err := h.salesUseCase.ListOrders(c.Request().Context(), filter)
    if err != nil {
        return err
    }

    return c.JSON(http.StatusOK, response.SuccessWithPagination(orders, filter.Page, filter.PerPage, total))
}

func (h *SalesHandler) VoidOrder(c echo.Context) error {
    id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

    var req request.VoidOrderRequest
    if err := c.Bind(&req); err != nil {
        return err
    }

    if err := h.salesUseCase.VoidOrder(c.Request().Context(), id, req.Reason); err != nil {
        return err
    }

    return c.JSON(http.StatusOK, response.Success(map[string]string{"message": "Order voided successfully"}))
}

// RefundOrder godoc
// @Summary Refund an order
// @Tags Sales
// @Accept json
// @Produce json
// @Param id path int true "Order ID"
// @Param request body request.RefundOrderRequest true "Refund data"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.ErrorResponse
// @Router /v1/sales/orders/{id}/refund [post]
func (h *SalesHandler) RefundOrder(c echo.Context) error {
    id, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        return echo.NewHTTPError(http.StatusBadRequest, "Invalid order ID")
    }

    var req request.RefundOrderRequest
    if err := c.Bind(&req); err != nil {
        return err
    }
    if err := c.Validate(&req); err != nil {
        return err
    }

    input := sales.RefundInput{
        OrderID:      id,
        RefundType:   req.RefundType,   // "full" or "partial"
        RefundAmount: req.RefundAmount,
        Items:        req.ToItemsInput(),
        Reason:       req.Reason,
        UserID:       getUserID(c),
    }

    if err := h.salesUseCase.RefundOrder(c.Request().Context(), id, input); err != nil {
        return err
    }

    return c.JSON(http.StatusOK, response.Success(map[string]string{"message": "Order refunded successfully"}))
}

// Helper functions
func getUserID(c echo.Context) int64 {
    return c.Get("user_id").(int64)
}

func getOutletID(c echo.Context) int64 {
    return c.Get("outlet_id").(int64)
}

func getPageParam(c echo.Context) int {
    page, _ := strconv.Atoi(c.QueryParam("page"))
    if page < 1 {
        return 1
    }
    return page
}

func getPerPageParam(c echo.Context) int {
    perPage, _ := strconv.Atoi(c.QueryParam("per_page"))
    if perPage < 1 || perPage > 100 {
        return 20
    }
    return perPage
}
```

### 5. Middleware (Echo)

```go
// internal/delivery/http/middleware/auth.go
package middleware

import (
    "strings"

    "github.com/labstack/echo/v4"
    "github.com/your-org/nexora/internal/pkg/errs"
    "github.com/your-org/nexora/internal/pkg/jwt"
)

func Auth(jwtService jwt.JWTService) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            authHeader := c.Request().Header.Get("Authorization")
            if authHeader == "" {
                return errs.NewUnauthorizedError("Missing authorization header")
            }

            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                return errs.NewUnauthorizedError("Invalid token format")
            }

            claims, err := jwtService.ValidateToken(parts[1])
            if err != nil {
                return errs.NewUnauthorizedError("Invalid or expired token")
            }

            // Set user context (multi-role support)
            c.Set("user_id", claims.UserID)
            c.Set("email", claims.Email)
            c.Set("outlet_id", claims.ActiveOutletID)       // Active outlet
            c.Set("permissions", claims.Permissions)         // Permissions for active outlet
            c.Set("available_outlets", claims.AvailableOutlets) // All accessible outlets

            return next(c)
        }
    }
}

func RequirePermission(resource, action string) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            permissions, ok := c.Get("permissions").(map[string][]string)
            if !ok {
                return errs.NewForbiddenError("No permissions found")
            }

            resourcePerms, ok := permissions[resource]
            if !ok {
                return errs.NewForbiddenError("Insufficient permissions")
            }

            for _, p := range resourcePerms {
                if p == action || p == "*" {
                    return next(c)
                }
            }

            return errs.NewForbiddenError("Insufficient permissions")
        }
    }

}
```

### 6. Centralized Error Handler (Echo)

```go
// internal/delivery/http/error_handler.go
package http

import (
    "net/http"

    "github.com/labstack/echo/v4"
    "github.com/your-org/nexora/internal/pkg/errs"
)

func CustomHTTPErrorHandler(err error, c echo.Context) {
    if c.Response().Committed {
        return
    }

    var (
        code    = http.StatusInternalServerError
        errCode = "INTERNAL_ERROR"
        message = "An unexpected error occurred"
    )

    switch e := err.(type) {
    case *errs.AppError:
        code = e.HTTPCode
        errCode = e.Code
        message = e.Message
    case *echo.HTTPError:
        code = e.Code
        message = e.Message.(string)
        errCode = "HTTP_ERROR"
    }

    c.JSON(code, map[string]interface{}{
        "success": false,
        "error": map[string]interface{}{
            "code":    errCode,
            "message": message,
        },
    })
}
```

### 7. Custom Validator (Echo)

```go
// internal/delivery/http/validator.go
package http

import (
    "github.com/go-playground/validator/v10"
    "github.com/labstack/echo/v4"
)

type CustomValidator struct {
    validator *validator.Validate
}

func NewValidator() *CustomValidator {
    v := validator.New()
    
    // Register custom validations
    v.RegisterValidation("phone", validatePhone)
    v.RegisterValidation("sku", validateSKU)
    
    return &CustomValidator{validator: v}
}

func (cv *CustomValidator) Validate(i interface{}) error {
    if err := cv.validator.Struct(i); err != nil {
        return echo.NewHTTPError(400, formatValidationErrors(err))
    }
    return nil
}

func validatePhone(fl validator.FieldLevel) bool {
    // +62xxx or 08xxx format
    phone := fl.Field().String()
    return len(phone) >= 10 && len(phone) <= 15
}

func validateSKU(fl validator.FieldLevel) bool {
    sku := fl.Field().String()
    return len(sku) >= 3 && len(sku) <= 50
}
```

### 8. Router (Echo)

```go
// internal/delivery/http/router.go
package http

import (
    "github.com/labstack/echo/v4"
    echoMiddleware "github.com/labstack/echo/v4/middleware"
    echoSwagger "github.com/swaggo/echo-swagger"

    "github.com/your-org/nexora/internal/delivery/http/handler"
    "github.com/your-org/nexora/internal/delivery/http/middleware"
    "github.com/your-org/nexora/internal/pkg/jwt"
)

func NewRouter(
    e *echo.Echo,
    authHandler *handler.AuthHandler,
    productHandler *handler.ProductHandler,
    salesHandler *handler.SalesHandler,
    inventoryHandler *handler.InventoryHandler,
    customerHandler *handler.CustomerHandler,
    reportHandler *handler.ReportHandler,
    warehouseHandler *handler.WarehouseHandler,
    financeHandler *handler.FinanceHandler,
    jwtService jwt.JWTService,
) {
    // Custom error handler
    e.HTTPErrorHandler = CustomHTTPErrorHandler
    
    // Custom validator
    e.Validator = NewValidator()

    // Global middleware
    e.Use(echoMiddleware.Recover())
    e.Use(echoMiddleware.RequestID())
    e.Use(middleware.Logger())
    e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
        AllowOrigins: []string{"http://localhost:3000", "https://pos.example.com"},
        AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.PATCH},
        AllowHeaders: []string{echo.HeaderAuthorization, echo.HeaderContentType},
    }))
    e.Use(echoMiddleware.RateLimiter(echoMiddleware.NewRateLimiterMemoryStore(20)))

    // Health check
    e.GET("/health", func(c echo.Context) error {
        return c.JSON(200, map[string]string{"status": "ok"})
    })

    // Swagger docs
    e.GET("/swagger/*", echoSwagger.WrapHandler)

    // API v1
    v1 := e.Group("/v1")

    // Public routes
    auth := v1.Group("/auth")
    auth.POST("/login", authHandler.Login)
    auth.POST("/refresh", authHandler.RefreshToken)

    // Protected routes
    protected := v1.Group("")
    protected.Use(middleware.Auth(jwtService))

    // Auth (protected)
    protected.POST("/auth/logout", authHandler.Logout)
    protected.POST("/auth/switch-outlet", authHandler.SwitchOutlet)  // Multi-outlet support
    protected.GET("/auth/me", authHandler.GetCurrentUser)

    // Products
    products := protected.Group("/products")
    products.GET("", productHandler.List)
    products.GET("/:id", productHandler.Get)
    products.POST("", productHandler.Create, middleware.RequirePermission("products", "create"))
    products.PUT("/:id", productHandler.Update, middleware.RequirePermission("products", "update"))
    products.DELETE("/:id", productHandler.Delete, middleware.RequirePermission("products", "delete"))

    // Sales
    sales := protected.Group("/sales")
    sales.POST("/orders", salesHandler.CreateOrder, middleware.RequirePermission("sales", "create"))
    sales.GET("/orders", salesHandler.ListOrders)
    sales.GET("/orders/:id", salesHandler.GetOrder)
    sales.POST("/orders/:id/void", salesHandler.VoidOrder, middleware.RequirePermission("sales", "void"))
    sales.POST("/orders/:id/refund", salesHandler.RefundOrder, middleware.RequirePermission("sales", "refund"))

    // Inventory
    inventory := protected.Group("/inventory")
    inventory.GET("", inventoryHandler.List)
    inventory.POST("/adjust", inventoryHandler.Adjust, middleware.RequirePermission("inventory", "adjust"))
    inventory.POST("/transfer", inventoryHandler.Transfer, middleware.RequirePermission("inventory", "transfer"))

    // Warehouse
    warehouse := protected.Group("/warehouses")
    warehouse.GET("", warehouseHandler.List)
    warehouse.GET("/:id", warehouseHandler.Get)
    warehouse.POST("", warehouseHandler.Create, middleware.RequirePermission("warehouse", "create"))
    warehouse.GET("/:id/stocks", warehouseHandler.ListStocks)
    warehouse.POST("/transfers", warehouseHandler.CreateTransfer, middleware.RequirePermission("warehouse", "transfer"))

    // Customers
    customers := protected.Group("/customers")
    customers.GET("", customerHandler.List)
    customers.GET("/:id", customerHandler.Get)
    customers.POST("", customerHandler.Create)
    customers.PUT("/:id", customerHandler.Update)

    // Finance
    finance := protected.Group("/finance")
    finance.GET("/transactions", financeHandler.ListTransactions)
    finance.GET("/cash-sessions", financeHandler.ListCashSessions)
    finance.POST("/cash-sessions/open", financeHandler.OpenCashSession)
    finance.POST("/cash-sessions/:id/close", financeHandler.CloseCashSession)
    finance.POST("/expenses", financeHandler.CreateExpense, middleware.RequirePermission("finance", "create_expense"))

    // Reports
    reports := protected.Group("/reports")
    reports.Use(middleware.RequirePermission("reports", "read"))
    reports.GET("/sales/summary", reportHandler.SalesSummary)
    reports.GET("/inventory", reportHandler.Inventory)
    reports.GET("/financial", reportHandler.Financial)
    reports.POST("/export", reportHandler.Export)
}
```

## Dependencies (go.mod)

```go
module github.com/your-org/nexora

go 1.23

require (
    // HTTP Framework
    github.com/labstack/echo/v4 v4.12.0
    
    // GraphQL (Phase 2)
    // github.com/99designs/gqlgen v0.17.45
    
    // Database
    gorm.io/gorm v1.25.9
    gorm.io/driver/postgres v1.5.7
    github.com/jackc/pgx/v5 v5.5.5
    
    // Cache
    github.com/redis/go-redis/v9 v9.5.1
    
    // Message Brokers (Pluggable - use one or more)
    github.com/rabbitmq/amqp091-go v1.9.0  // RabbitMQ
    github.com/IBM/sarama v1.43.0           // Kafka
    github.com/nats-io/nats.go v1.34.0      // NATS
    
    // Storage
    github.com/minio/minio-go/v7 v7.0.70
    
    // Auth & Security
    github.com/golang-jwt/jwt/v5 v5.2.1
    golang.org/x/crypto v0.22.0
    
    // Validation & Config
    github.com/go-playground/validator/v10 v10.19.0
    github.com/spf13/viper v1.18.2
    
    // Logging & Utilities
    go.uber.org/zap v1.27.0
    github.com/google/uuid v1.6.0
    
    // Swagger
    github.com/swaggo/echo-swagger v1.4.1
    github.com/swaggo/swag v1.16.3
)
```

## Makefile

```makefile
.PHONY: build run test migrate seed lint docker-build docker-up swagger graphql

# Build
build:
	go build -o bin/api cmd/api/main.go

# Run locally
run:
	go run cmd/api/main.go

# Run with hot reload
dev:
	air

# Run tests
test:
	go test -v -cover ./...

# Run tests with coverage report
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Database migrations
migrate-up:
	migrate -path internal/infrastructure/database/migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path internal/infrastructure/database/migrations -database "$(DATABASE_URL)" down

migrate-create:
	migrate create -ext sql -dir internal/infrastructure/database/migrations -seq $(name)

# Seed database
seed:
	go run scripts/seed/main.go

# Lint
lint:
	golangci-lint run ./...

# Generate Swagger docs
swagger:
	swag init -g cmd/api/main.go -o api/docs

# Generate GraphQL (Phase 2)
graphql:
	go run github.com/99designs/gqlgen generate


# Docker
docker-build:
	docker build -t pos-backend:latest -f deployments/docker/Dockerfile .

docker-up:
	docker-compose -f deployments/docker/docker-compose.yml up -d

docker-down:
	docker-compose -f deployments/docker/docker-compose.yml down
```

## Infrastructure Components

### 1. Configuration

```go
// config/config.go
package config

import (
    "time"
    "github.com/spf13/viper"
)

type Config struct {
    App      AppConfig      `mapstructure:"app"`
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    Broker   BrokerConfig   `mapstructure:"broker"`  // Pluggable message broker
    JWT      JWTConfig      `mapstructure:"jwt"`
    MinIO    MinIOConfig    `mapstructure:"minio"`
}

type AppConfig struct {
    Name        string `mapstructure:"name"`
    Environment string `mapstructure:"environment"` // development, staging, production
    Debug       bool   `mapstructure:"debug"`
}

type ServerConfig struct {
    Host         string        `mapstructure:"host"`
    Port         int           `mapstructure:"port"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout"`
    WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

type DatabaseConfig struct {
    Host            string        `mapstructure:"host"`
    Port            int           `mapstructure:"port"`
    User            string        `mapstructure:"user"`
    Password        string        `mapstructure:"password"`
    DBName          string        `mapstructure:"dbname"`
    SSLMode         string        `mapstructure:"sslmode"`
    MaxOpenConns    int           `mapstructure:"max_open_conns"`
    MaxIdleConns    int           `mapstructure:"max_idle_conns"`
    ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    Password string `mapstructure:"password"`
    DB       int    `mapstructure:"db"`
}

// BrokerConfig - Pluggable message broker configuration
type BrokerConfig struct {
    Type     string           `mapstructure:"type"` // rabbitmq, kafka, nats, redis
    RabbitMQ RabbitMQConfig   `mapstructure:"rabbitmq"`
    Kafka    KafkaConfig      `mapstructure:"kafka"`
    NATS     NATSConfig       `mapstructure:"nats"`
}

type RabbitMQConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    User     string `mapstructure:"user"`
    Password string `mapstructure:"password"`
    VHost    string `mapstructure:"vhost"`
}

type KafkaConfig struct {
    Brokers       []string `mapstructure:"brokers"`
    ClientID      string   `mapstructure:"client_id"`
    ConsumerGroup string   `mapstructure:"consumer_group"`
}

type NATSConfig struct {
    URL       string `mapstructure:"url"`
    ClusterID string `mapstructure:"cluster_id"`
    ClientID  string `mapstructure:"client_id"`
}

type JWTConfig struct {
    SecretKey       string        `mapstructure:"secret_key"`
    AccessTokenTTL  time.Duration `mapstructure:"access_token_ttl"`
    RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
    Issuer          string        `mapstructure:"issuer"`
}

type MinIOConfig struct {
    Endpoint  string `mapstructure:"endpoint"`
    AccessKey string `mapstructure:"access_key"`
    SecretKey string `mapstructure:"secret_key"`
    Bucket    string `mapstructure:"bucket"`
    UseSSL    bool   `mapstructure:"use_ssl"`
}

func Load(path string) (*Config, error) {
    viper.SetConfigFile(path)
    viper.AutomaticEnv()

    if err := viper.ReadInConfig(); err != nil {
        return nil, err
    }

    var cfg Config
    if err := viper.Unmarshal(&cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}
```

```yaml
# config/config.yaml
app:
  name: nexora
  environment: development
  debug: true

server:
  host: 0.0.0.0
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

database:
  host: localhost
  port: 5432
  user: postgres
  password: postgres
  dbname: nexora
  sslmode: disable
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m

redis:
  host: localhost
  port: 6379
  password: ""
  db: 0

# Pluggable Message Broker - switch by changing "type"
broker:
  type: rabbitmq  # Options: rabbitmq, kafka, nats
  
  # RabbitMQ configuration (used when type: rabbitmq)
  rabbitmq:
    host: localhost
    port: 5672
    user: guest
    password: guest
    vhost: /
  
  # Kafka configuration (used when type: kafka)
  # kafka:
  #   brokers:
  #     - localhost:9092
  #     - localhost:9093
  #   client_id: nexora-api
  #   consumer_group: nexora-consumers
  
  # NATS configuration (used when type: nats)
  # nats:
  #   url: nats://localhost:4222
  #   cluster_id: nexora-cluster
  #   client_id: nexora-api

jwt:
  secret_key: your-secret-key-min-32-chars-long
  access_token_ttl: 15m
  refresh_token_ttl: 168h  # 7 days
  issuer: nexora

minio:
  endpoint: localhost:9000
  access_key: minioadmin
  secret_key: minioadmin
  bucket: nexora
  use_ssl: false
```

### 2. Database Connection

```go
// internal/infrastructure/database/postgres.go
package database

import (
    "fmt"
    "time"

    "go.uber.org/zap"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"

    "github.com/your-org/nexora/config"

)

func NewPostgresDB(cfg config.DatabaseConfig, log *zap.Logger) (*gorm.DB, error) {
    dsn := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
        cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
    )

    gormConfig := &gorm.Config{
        Logger: logger.Default.LogMode(logger.Info),
    }

    db, err := gorm.Open(postgres.Open(dsn), gormConfig)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    sqlDB, err := db.DB()
    if err != nil {
        return nil, fmt.Errorf("failed to get underlying DB: %w", err)
    }

    // Configure connection pool
    sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
    sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
    sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

    log.Info("Connected to PostgreSQL",
        zap.String("host", cfg.Host),
        zap.Int("port", cfg.Port),
        zap.String("database", cfg.DBName),
    )

    return db, nil
}
```

```go
// internal/infrastructure/database/transaction_manager.go
package database

import (
    "context"

    "gorm.io/gorm"
)

type txKey struct{}

type TransactionManager struct {
    db *gorm.DB
}

func NewTransactionManager(db *gorm.DB) *TransactionManager {
    return &TransactionManager{db: db}
}

func (tm *TransactionManager) WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
    tx := tm.db.Begin()
    if tx.Error != nil {
        return tx.Error
    }

    // Store transaction in context
    ctx = context.WithValue(ctx, txKey{}, tx)

    if err := fn(ctx); err != nil {
        tx.Rollback()
        return err
    }

    return tx.Commit().Error
}

// GetTx retrieves transaction from context, or returns the original DB
func GetTx(ctx context.Context, db *gorm.DB) *gorm.DB {
    if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
        return tx
    }
    return db
}
```

### 3. Redis Cache

```go
// internal/infrastructure/cache/redis.go
package cache

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"

    "github.com/your-org/nexora/config"
)

type RedisCache struct {
    client *redis.Client
    logger *zap.Logger
}

func NewRedisCache(cfg config.RedisConfig, logger *zap.Logger) (*RedisCache, error) {
    client := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
        Password: cfg.Password,
        DB:       cfg.DB,
    })

    // Test connection
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := client.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("failed to connect to Redis: %w", err)
    }

    logger.Info("Connected to Redis",
        zap.String("host", cfg.Host),
        zap.Int("port", cfg.Port),
    )

    return &RedisCache{
        client: client,
        logger: logger,
    }, nil
}

func (c *RedisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
    data, err := json.Marshal(value)
    if err != nil {
        return err
    }
    return c.client.Set(ctx, key, data, ttl).Err()
}

func (c *RedisCache) Get(ctx context.Context, key string, dest any) error {
    data, err := c.client.Get(ctx, key).Bytes()
    if err != nil {
        return err
    }
    return json.Unmarshal(data, dest)
}

func (c *RedisCache) Delete(ctx context.Context, keys ...string) error {
    return c.client.Del(ctx, keys...).Err()
}

func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
    result, err := c.client.Exists(ctx, key).Result()
    return result > 0, err
}

// Increment for counters (e.g., order sequence)
func (c *RedisCache) Increment(ctx context.Context, key string) (int64, error) {
    return c.client.Incr(ctx, key).Result()
}

// SetNX for distributed locks
func (c *RedisCache) SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
    return c.client.SetNX(ctx, key, value, ttl).Result()
}

func (c *RedisCache) Close() error {
    return c.client.Close()
}
```

### 4. RabbitMQ Message Queue

```go
// internal/infrastructure/queue/rabbitmq.go
package queue

import (
    "context"
    "encoding/json"
    "fmt"
    "sync"
    "time"

    amqp "github.com/rabbitmq/amqp091-go"
    "go.uber.org/zap"

    "github.com/your-org/nexora/config"
)

type RabbitMQ struct {
    conn    *amqp.Connection
    channel *amqp.Channel
    logger  *zap.Logger
    url     string
    mu      sync.RWMutex
}

func NewRabbitMQ(cfg config.RabbitMQConfig, logger *zap.Logger) (*RabbitMQ, error) {
    url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
        cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.VHost,
    )

    conn, err := amqp.Dial(url)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
    }

    channel, err := conn.Channel()
    if err != nil {
        conn.Close()
        return nil, fmt.Errorf("failed to open channel: %w", err)
    }

    rmq := &RabbitMQ{
        conn:    conn,
        channel: channel,
        logger:  logger,
        url:     url,
    }

    // Setup reconnection
    go rmq.handleReconnect()

    logger.Info("Connected to RabbitMQ",
        zap.String("host", cfg.Host),
        zap.Int("port", cfg.Port),
    )

    return rmq, nil
}

func (r *RabbitMQ) handleReconnect() {
    for {
        reason, ok := <-r.conn.NotifyClose(make(chan *amqp.Error))
        if !ok {
            r.logger.Info("RabbitMQ connection closed gracefully")
            return
        }

        r.logger.Error("RabbitMQ connection lost", zap.Error(reason))

        for {
            time.Sleep(5 * time.Second)

            conn, err := amqp.Dial(r.url)
            if err != nil {
                r.logger.Error("Failed to reconnect to RabbitMQ", zap.Error(err))
                continue
            }

            channel, err := conn.Channel()
            if err != nil {
                r.logger.Error("Failed to open channel", zap.Error(err))
                conn.Close()
                continue
            }

            r.mu.Lock()
            r.conn = conn
            r.channel = channel
            r.mu.Unlock()

            r.logger.Info("Reconnected to RabbitMQ")
            break
        }
    }
}

// DeclareExchange creates an exchange
func (r *RabbitMQ) DeclareExchange(name, kind string) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    return r.channel.ExchangeDeclare(
        name,  // name
        kind,  // type: direct, fanout, topic, headers
        true,  // durable
        false, // auto-deleted
        false, // internal
        false, // no-wait
        nil,   // arguments
    )
}

// DeclareQueue creates a queue
func (r *RabbitMQ) DeclareQueue(name string) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    _, err := r.channel.QueueDeclare(
        name,  // name
        true,  // durable
        false, // delete when unused
        false, // exclusive
        false, // no-wait
        amqp.Table{
            "x-dead-letter-exchange": "dlx",
        },
    )
    return err
}

// BindQueue binds queue to exchange
func (r *RabbitMQ) BindQueue(queueName, routingKey, exchangeName string) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    return r.channel.QueueBind(queueName, routingKey, exchangeName, false, nil)
}

// Publish sends a message to an exchange
func (r *RabbitMQ) Publish(ctx context.Context, exchange, routingKey string, message any) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    body, err := json.Marshal(message)
    if err != nil {
        return fmt.Errorf("failed to marshal message: %w", err)
    }

    return r.channel.PublishWithContext(
        ctx,
        exchange,
        routingKey,
        false,
        false,
        amqp.Publishing{
            ContentType:  "application/json",
            DeliveryMode: amqp.Persistent,
            Timestamp:    time.Now(),
            Body:         body,
        },
    )
}

// Subscribe consumes messages from a queue
func (r *RabbitMQ) Subscribe(queueName string, handler func([]byte) error) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    msgs, err := r.channel.Consume(queueName, "", false, false, false, false, nil)
    if err != nil {
        return fmt.Errorf("failed to register consumer: %w", err)
    }

    go func() {
        for msg := range msgs {
            if err := handler(msg.Body); err != nil {
                r.logger.Error("Failed to process message",
                    zap.Error(err),
                    zap.String("queue", queueName),
                )
                msg.Nack(false, true) // requeue
                continue
            }
            msg.Ack(false)
        }
    }()

    return nil
}

func (r *RabbitMQ) Close() error {
    r.mu.Lock()
    defer r.mu.Unlock()

    if r.channel != nil {
        r.channel.Close()
    }
    if r.conn != nil {
        return r.conn.Close()
    }
    return nil
}
```

### 5. Event Publisher Interface

### 5. Message Broker Abstraction (Pluggable)

The message broker is abstracted so you can easily swap between RabbitMQ, Kafka, NATS, Redis Pub/Sub, or any other broker.

```go
// internal/pkg/broker/broker.go
package broker

import (
    "context"
)

// Message represents a message to be published
type Message struct {
    ID          string            `json:"id"`
    Topic       string            `json:"topic"`
    Key         string            `json:"key,omitempty"` // For Kafka partitioning
    Payload     []byte            `json:"payload"`
    Headers     map[string]string `json:"headers,omitempty"`
    Timestamp   int64             `json:"timestamp"`
    ContentType string            `json:"content_type"`
}

// MessageHandler processes a received message
type MessageHandler func(ctx context.Context, msg *Message) error

// Publisher defines the interface for publishing messages
type Publisher interface {
    // Publish sends a message to the specified topic
    Publish(ctx context.Context, msg *Message) error
    
    // PublishBatch sends multiple messages (for efficiency)
    PublishBatch(ctx context.Context, msgs []*Message) error
    
    // Close closes the publisher connection
    Close() error
}

// Subscriber defines the interface for subscribing to messages
type Subscriber interface {
    // Subscribe registers a handler for a topic
    Subscribe(ctx context.Context, topic string, handler MessageHandler) error
    
    // SubscribeWithGroup subscribes with a consumer group (for load balancing)
    SubscribeWithGroup(ctx context.Context, topic, group string, handler MessageHandler) error
    
    // Unsubscribe removes subscription for a topic
    Unsubscribe(topic string) error
    
    // Close closes the subscriber connection
    Close() error
}

// Broker combines Publisher and Subscriber
type Broker interface {
    Publisher
    Subscriber
    
    // Health checks if the broker connection is healthy
    Health(ctx context.Context) error
}

// BrokerType represents the type of message broker
type BrokerType string

const (
    BrokerTypeRabbitMQ BrokerType = "rabbitmq"
    BrokerTypeKafka    BrokerType = "kafka"
    BrokerTypeNATS     BrokerType = "nats"
    BrokerTypeRedis    BrokerType = "redis"
)
```

```go
// internal/pkg/broker/config.go
package broker

import "time"

// Config holds broker configuration
type Config struct {
    Type     BrokerType `mapstructure:"type"` // rabbitmq, kafka, nats, redis
    
    // RabbitMQ specific
    RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
    
    // Kafka specific
    Kafka KafkaConfig `mapstructure:"kafka"`
    
    // NATS specific
    NATS NATSConfig `mapstructure:"nats"`
    
    // Redis specific (for Redis Pub/Sub)
    Redis RedisConfig `mapstructure:"redis"`
}

type RabbitMQConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    User     string `mapstructure:"user"`
    Password string `mapstructure:"password"`
    VHost    string `mapstructure:"vhost"`
}

type KafkaConfig struct {
    Brokers       []string      `mapstructure:"brokers"`
    ClientID      string        `mapstructure:"client_id"`
    ConsumerGroup string        `mapstructure:"consumer_group"`
    SASL          SASLConfig    `mapstructure:"sasl"`
    TLS           TLSConfig     `mapstructure:"tls"`
}

type SASLConfig struct {
    Enabled   bool   `mapstructure:"enabled"`
    Mechanism string `mapstructure:"mechanism"` // PLAIN, SCRAM-SHA-256, SCRAM-SHA-512
    Username  string `mapstructure:"username"`
    Password  string `mapstructure:"password"`
}

type TLSConfig struct {
    Enabled  bool   `mapstructure:"enabled"`
    CertFile string `mapstructure:"cert_file"`
    KeyFile  string `mapstructure:"key_file"`
    CAFile   string `mapstructure:"ca_file"`
}

type NATSConfig struct {
    URL           string        `mapstructure:"url"`
    ClusterID     string        `mapstructure:"cluster_id"`
    ClientID      string        `mapstructure:"client_id"`
    ConnectTimeout time.Duration `mapstructure:"connect_timeout"`
}

type RedisConfig struct {
    Host     string `mapstructure:"host"`
    Port     int    `mapstructure:"port"`
    Password string `mapstructure:"password"`
    DB       int    `mapstructure:"db"`
}
```

```go
// internal/pkg/broker/factory.go
package broker

import (
    "fmt"

    "go.uber.org/zap"
)

// NewBroker creates a broker based on configuration (Factory Pattern)
func NewBroker(cfg Config, logger *zap.Logger) (Broker, error) {
    switch cfg.Type {
    case BrokerTypeRabbitMQ:
        return NewRabbitMQBroker(cfg.RabbitMQ, logger)
    case BrokerTypeKafka:
        return NewKafkaBroker(cfg.Kafka, logger)
    case BrokerTypeNATS:
        return NewNATSBroker(cfg.NATS, logger)
    case BrokerTypeRedis:
        return NewRedisBroker(cfg.Redis, logger)
    default:
        return nil, fmt.Errorf("unsupported broker type: %s", cfg.Type)
    }
}
```

#### RabbitMQ Implementation

```go
// internal/infrastructure/broker/rabbitmq.go
package broker

import (
    "context"
    "encoding/json"
    "fmt"
    "sync"
    "time"

    amqp "github.com/rabbitmq/amqp091-go"
    "go.uber.org/zap"

    "github.com/your-org/nexora/internal/pkg/broker"
)

type RabbitMQBroker struct {
    conn      *amqp.Connection
    channel   *amqp.Channel
    logger    *zap.Logger
    url       string
    mu        sync.RWMutex
    consumers map[string]<-chan amqp.Delivery
}

func NewRabbitMQBroker(cfg broker.RabbitMQConfig, logger *zap.Logger) (broker.Broker, error) {
    url := fmt.Sprintf("amqp://%s:%s@%s:%d/%s",
        cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.VHost,
    )

    conn, err := amqp.Dial(url)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
    }

    channel, err := conn.Channel()
    if err != nil {
        conn.Close()
        return nil, fmt.Errorf("failed to open channel: %w", err)
    }

    rmq := &RabbitMQBroker{
        conn:      conn,
        channel:   channel,
        logger:    logger,
        url:       url,
        consumers: make(map[string]<-chan amqp.Delivery),
    }

    // Declare exchange
    if err := channel.ExchangeDeclare("domain.events", "topic", true, false, false, false, nil); err != nil {
        return nil, err
    }

    go rmq.handleReconnect()

    return rmq, nil
}

func (r *RabbitMQBroker) Publish(ctx context.Context, msg *broker.Message) error {
    r.mu.RLock()
    defer r.mu.RUnlock()

    return r.channel.PublishWithContext(
        ctx,
        "domain.events",
        msg.Topic,
        false,
        false,
        amqp.Publishing{
            ContentType:  msg.ContentType,
            DeliveryMode: amqp.Persistent,
            Timestamp:    time.Unix(msg.Timestamp, 0),
            MessageId:    msg.ID,
            Body:         msg.Payload,
            Headers:      convertHeaders(msg.Headers),
        },
    )
}

func (r *RabbitMQBroker) PublishBatch(ctx context.Context, msgs []*broker.Message) error {
    for _, msg := range msgs {
        if err := r.Publish(ctx, msg); err != nil {
            return err
        }
    }
    return nil
}

func (r *RabbitMQBroker) Subscribe(ctx context.Context, topic string, handler broker.MessageHandler) error {
    return r.SubscribeWithGroup(ctx, topic, "", handler)
}

func (r *RabbitMQBroker) SubscribeWithGroup(ctx context.Context, topic, group string, handler broker.MessageHandler) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    queueName := topic
    if group != "" {
        queueName = fmt.Sprintf("%s.%s", topic, group)
    }

    // Declare queue
    _, err := r.channel.QueueDeclare(queueName, true, false, false, false, nil)
    if err != nil {
        return err
    }

    // Bind queue to exchange
    if err := r.channel.QueueBind(queueName, topic, "domain.events", false, nil); err != nil {
        return err
    }

    msgs, err := r.channel.Consume(queueName, "", false, false, false, false, nil)
    if err != nil {
        return err
    }

    r.consumers[topic] = msgs

    go func() {
        for msg := range msgs {
            brokerMsg := &broker.Message{
                ID:          msg.MessageId,
                Topic:       msg.RoutingKey,
                Payload:     msg.Body,
                Headers:     convertAMQPHeaders(msg.Headers),
                Timestamp:   msg.Timestamp.Unix(),
                ContentType: msg.ContentType,
            }

            if err := handler(ctx, brokerMsg); err != nil {
                r.logger.Error("Failed to handle message", zap.Error(err))
                msg.Nack(false, true)
                continue
            }
            msg.Ack(false)
        }
    }()

    return nil
}

func (r *RabbitMQBroker) Unsubscribe(topic string) error {
    // Implementation
    return nil
}

func (r *RabbitMQBroker) Health(ctx context.Context) error {
    if r.conn.IsClosed() {
        return fmt.Errorf("rabbitmq connection closed")
    }
    return nil
}

func (r *RabbitMQBroker) Close() error {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    if r.channel != nil {
        r.channel.Close()
    }
    if r.conn != nil {
        return r.conn.Close()
    }
    return nil
}

func (r *RabbitMQBroker) handleReconnect() {
    // Reconnection logic...
}

func convertHeaders(h map[string]string) amqp.Table {
    table := make(amqp.Table)
    for k, v := range h {
        table[k] = v
    }
    return table
}

func convertAMQPHeaders(h amqp.Table) map[string]string {
    headers := make(map[string]string)
    for k, v := range h {
        if s, ok := v.(string); ok {
            headers[k] = s
        }
    }
    return headers
}
```

#### Kafka Implementation

```go
// internal/infrastructure/broker/kafka.go
package broker

import (
    "context"
    "fmt"

    "github.com/IBM/sarama"
    "go.uber.org/zap"

    "github.com/your-org/nexora/internal/pkg/broker"
)

type KafkaBroker struct {
    producer sarama.SyncProducer
    consumer sarama.ConsumerGroup
    logger   *zap.Logger
    cfg      broker.KafkaConfig
}

func NewKafkaBroker(cfg broker.KafkaConfig, logger *zap.Logger) (broker.Broker, error) {
    config := sarama.NewConfig()
    config.Producer.Return.Successes = true
    config.Producer.RequiredAcks = sarama.WaitForAll
    config.Producer.Retry.Max = 3
    config.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
    config.Consumer.Offsets.Initial = sarama.OffsetNewest

    // SASL configuration
    if cfg.SASL.Enabled {
        config.Net.SASL.Enable = true
        config.Net.SASL.User = cfg.SASL.Username
        config.Net.SASL.Password = cfg.SASL.Password
        config.Net.SASL.Mechanism = sarama.SASLMechanism(cfg.SASL.Mechanism)
    }

    producer, err := sarama.NewSyncProducer(cfg.Brokers, config)
    if err != nil {
        return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
    }

    consumer, err := sarama.NewConsumerGroup(cfg.Brokers, cfg.ConsumerGroup, config)
    if err != nil {
        producer.Close()
        return nil, fmt.Errorf("failed to create Kafka consumer: %w", err)
    }

    return &KafkaBroker{
        producer: producer,
        consumer: consumer,
        logger:   logger,
        cfg:      cfg,
    }, nil
}

func (k *KafkaBroker) Publish(ctx context.Context, msg *broker.Message) error {
    kafkaMsg := &sarama.ProducerMessage{
        Topic: msg.Topic,
        Key:   sarama.StringEncoder(msg.Key),
        Value: sarama.ByteEncoder(msg.Payload),
        Headers: convertToKafkaHeaders(msg.Headers),
    }

    _, _, err := k.producer.SendMessage(kafkaMsg)
    return err
}

func (k *KafkaBroker) PublishBatch(ctx context.Context, msgs []*broker.Message) error {
    kafkaMsgs := make([]*sarama.ProducerMessage, len(msgs))
    for i, msg := range msgs {
        kafkaMsgs[i] = &sarama.ProducerMessage{
            Topic: msg.Topic,
            Key:   sarama.StringEncoder(msg.Key),
            Value: sarama.ByteEncoder(msg.Payload),
        }
    }
    return k.producer.SendMessages(kafkaMsgs)
}

func (k *KafkaBroker) Subscribe(ctx context.Context, topic string, handler broker.MessageHandler) error {
    return k.SubscribeWithGroup(ctx, topic, k.cfg.ConsumerGroup, handler)
}

func (k *KafkaBroker) SubscribeWithGroup(ctx context.Context, topic, group string, handler broker.MessageHandler) error {
    consumerHandler := &kafkaConsumerHandler{
        handler: handler,
        logger:  k.logger,
    }

    go func() {
        for {
            if err := k.consumer.Consume(ctx, []string{topic}, consumerHandler); err != nil {
                k.logger.Error("Kafka consumer error", zap.Error(err))
            }
            if ctx.Err() != nil {
                return
            }
        }
    }()

    return nil
}

func (k *KafkaBroker) Unsubscribe(topic string) error {
    return nil // Kafka doesn't support dynamic unsubscribe
}

func (k *KafkaBroker) Health(ctx context.Context) error {
    // Check broker connectivity
    return nil
}

func (k *KafkaBroker) Close() error {
    if err := k.producer.Close(); err != nil {
        return err
    }
    return k.consumer.Close()
}

// kafkaConsumerHandler implements sarama.ConsumerGroupHandler
type kafkaConsumerHandler struct {
    handler broker.MessageHandler
    logger  *zap.Logger
}

func (h *kafkaConsumerHandler) Setup(_ sarama.ConsumerGroupSession) error   { return nil }
func (h *kafkaConsumerHandler) Cleanup(_ sarama.ConsumerGroupSession) error { return nil }

func (h *kafkaConsumerHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for msg := range claim.Messages() {
        brokerMsg := &broker.Message{
            Topic:     msg.Topic,
            Key:       string(msg.Key),
            Payload:   msg.Value,
            Timestamp: msg.Timestamp.Unix(),
            Headers:   convertFromKafkaHeaders(msg.Headers),
        }

        if err := h.handler(context.Background(), brokerMsg); err != nil {
            h.logger.Error("Failed to handle Kafka message", zap.Error(err))
            continue
        }
        session.MarkMessage(msg, "")
    }
    return nil
}

func convertToKafkaHeaders(h map[string]string) []sarama.RecordHeader {
    headers := make([]sarama.RecordHeader, 0, len(h))
    for k, v := range h {
        headers = append(headers, sarama.RecordHeader{Key: []byte(k), Value: []byte(v)})
    }
    return headers
}

func convertFromKafkaHeaders(h []*sarama.RecordHeader) map[string]string {
    headers := make(map[string]string)
    for _, header := range h {
        headers[string(header.Key)] = string(header.Value)
    }
    return headers
}
```

#### NATS Implementation

```go
// internal/infrastructure/broker/nats.go
package broker

import (
    "context"
    "fmt"
    "time"

    "github.com/nats-io/nats.go"
    "go.uber.org/zap"

    "github.com/your-org/nexora/internal/pkg/broker"
)

type NATSBroker struct {
    conn   *nats.Conn
    js     nats.JetStreamContext
    logger *zap.Logger
    subs   map[string]*nats.Subscription
}

func NewNATSBroker(cfg broker.NATSConfig, logger *zap.Logger) (broker.Broker, error) {
    opts := []nats.Option{
        nats.Name(cfg.ClientID),
        nats.Timeout(cfg.ConnectTimeout),
        nats.ReconnectWait(2 * time.Second),
        nats.MaxReconnects(-1), // Infinite reconnects
    }

    conn, err := nats.Connect(cfg.URL, opts...)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to NATS: %w", err)
    }

    // Create JetStream context for persistence
    js, err := conn.JetStream()
    if err != nil {
        conn.Close()
        return nil, fmt.Errorf("failed to create JetStream context: %w", err)
    }

    logger.Info("Connected to NATS", zap.String("url", cfg.URL))

    return &NATSBroker{
        conn:   conn,
        js:     js,
        logger: logger,
        subs:   make(map[string]*nats.Subscription),
    }, nil
}

func (n *NATSBroker) Publish(ctx context.Context, msg *broker.Message) error {
    natsMsg := &nats.Msg{
        Subject: msg.Topic,
        Data:    msg.Payload,
        Header:  convertToNATSHeaders(msg.Headers),
    }
    natsMsg.Header.Set("msg-id", msg.ID)
    natsMsg.Header.Set("content-type", msg.ContentType)

    _, err := n.js.PublishMsg(natsMsg)
    return err
}

func (n *NATSBroker) PublishBatch(ctx context.Context, msgs []*broker.Message) error {
    for _, msg := range msgs {
        if err := n.Publish(ctx, msg); err != nil {
            return err
        }
    }
    return nil
}

func (n *NATSBroker) Subscribe(ctx context.Context, topic string, handler broker.MessageHandler) error {
    return n.SubscribeWithGroup(ctx, topic, "", handler)
}

func (n *NATSBroker) SubscribeWithGroup(ctx context.Context, topic, group string, handler broker.MessageHandler) error {
    cb := func(msg *nats.Msg) {
        brokerMsg := &broker.Message{
            ID:          msg.Header.Get("msg-id"),
            Topic:       msg.Subject,
            Payload:     msg.Data,
            Headers:     convertFromNATSHeaders(msg.Header),
            ContentType: msg.Header.Get("content-type"),
        }

        if err := handler(ctx, brokerMsg); err != nil {
            n.logger.Error("Failed to handle NATS message", zap.Error(err))
            msg.Nak()
            return
        }
        msg.Ack()
    }

    var sub *nats.Subscription
    var err error

    if group != "" {
        sub, err = n.js.QueueSubscribe(topic, group, cb, nats.Durable(group))
    } else {
        sub, err = n.js.Subscribe(topic, cb)
    }

    if err != nil {
        return err
    }

    n.subs[topic] = sub
    return nil
}

func (n *NATSBroker) Unsubscribe(topic string) error {
    if sub, ok := n.subs[topic]; ok {
        return sub.Unsubscribe()
    }
    return nil
}

func (n *NATSBroker) Health(ctx context.Context) error {
    if !n.conn.IsConnected() {
        return fmt.Errorf("NATS not connected")
    }
    return nil
}

func (n *NATSBroker) Close() error {
    n.conn.Close()
    return nil
}

func convertToNATSHeaders(h map[string]string) nats.Header {
    header := make(nats.Header)
    for k, v := range h {
        header.Set(k, v)
    }
    return header
}

func convertFromNATSHeaders(h nats.Header) map[string]string {
    headers := make(map[string]string)
    for k, v := range h {
        if len(v) > 0 {
            headers[k] = v[0]
        }
    }
    return headers
}
```

#### Redis Pub/Sub Implementation

```go
// internal/infrastructure/broker/redis.go
package broker

import (
    "context"
    "encoding/json"
    "fmt"
    "sync"

    "github.com/redis/go-redis/v9"
    "go.uber.org/zap"

    "github.com/your-org/nexora/internal/pkg/broker"
)

type RedisBroker struct {
    client  *redis.Client
    pubsub  *redis.PubSub
    logger  *zap.Logger
    subs    map[string]context.CancelFunc
    mu      sync.RWMutex
}

func NewRedisBroker(cfg broker.RedisConfig, logger *zap.Logger) (broker.Broker, error) {
    client := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
        Password: cfg.Password,
        DB:       cfg.DB,
    })

    // Test connection
    ctx := context.Background()
    if err := client.Ping(ctx).Err(); err != nil {
        return nil, fmt.Errorf("failed to connect to Redis: %w", err)
    }

    logger.Info("Connected to Redis Pub/Sub",
        zap.String("host", cfg.Host),
        zap.Int("port", cfg.Port),
    )

    return &RedisBroker{
        client: client,
        logger: logger,
        subs:   make(map[string]context.CancelFunc),
    }, nil
}

func (r *RedisBroker) Publish(ctx context.Context, msg *broker.Message) error {
    // Wrap message with metadata for Redis
    redisMsg := map[string]interface{}{
        "id":           msg.ID,
        "payload":      msg.Payload,
        "headers":      msg.Headers,
        "timestamp":    msg.Timestamp,
        "content_type": msg.ContentType,
        "key":          msg.Key,
    }

    data, err := json.Marshal(redisMsg)
    if err != nil {
        return fmt.Errorf("failed to marshal message: %w", err)
    }

    return r.client.Publish(ctx, msg.Topic, data).Err()
}

func (r *RedisBroker) PublishBatch(ctx context.Context, msgs []*broker.Message) error {
    pipe := r.client.Pipeline()
    
    for _, msg := range msgs {
        redisMsg := map[string]interface{}{
            "id":           msg.ID,
            "payload":      msg.Payload,
            "headers":      msg.Headers,
            "timestamp":    msg.Timestamp,
            "content_type": msg.ContentType,
            "key":          msg.Key,
        }

        data, err := json.Marshal(redisMsg)
        if err != nil {
            return err
        }

        pipe.Publish(ctx, msg.Topic, data)
    }

    _, err := pipe.Exec(ctx)
    return err
}

func (r *RedisBroker) Subscribe(ctx context.Context, topic string, handler broker.MessageHandler) error {
    return r.SubscribeWithGroup(ctx, topic, "", handler)
}

func (r *RedisBroker) SubscribeWithGroup(ctx context.Context, topic, group string, handler broker.MessageHandler) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    // Create a cancellable context for this subscription
    subCtx, cancel := context.WithCancel(ctx)
    r.subs[topic] = cancel

    pubsub := r.client.Subscribe(subCtx, topic)

    go func() {
        defer pubsub.Close()

        ch := pubsub.Channel()
        for {
            select {
            case <-subCtx.Done():
                return
            case redisMsg, ok := <-ch:
                if !ok {
                    return
                }

                // Parse the wrapped message
                var msgData struct {
                    ID          string            `json:"id"`
                    Payload     json.RawMessage   `json:"payload"`
                    Headers     map[string]string `json:"headers"`
                    Timestamp   int64             `json:"timestamp"`
                    ContentType string            `json:"content_type"`
                    Key         string            `json:"key"`
                }

                if err := json.Unmarshal([]byte(redisMsg.Payload), &msgData); err != nil {
                    r.logger.Error("Failed to unmarshal Redis message", zap.Error(err))
                    continue
                }

                brokerMsg := &broker.Message{
                    ID:          msgData.ID,
                    Topic:       topic,
                    Key:         msgData.Key,
                    Payload:     msgData.Payload,
                    Headers:     msgData.Headers,
                    Timestamp:   msgData.Timestamp,
                    ContentType: msgData.ContentType,
                }

                if err := handler(subCtx, brokerMsg); err != nil {
                    r.logger.Error("Failed to handle Redis message",
                        zap.String("topic", topic),
                        zap.Error(err),
                    )
                    // Note: Redis Pub/Sub doesn't have ack/nack, message is lost if handler fails
                    // For reliable delivery, use Redis Streams instead
                }
            }
        }
    }()

    r.logger.Info("Subscribed to Redis topic", zap.String("topic", topic))
    return nil
}

func (r *RedisBroker) Unsubscribe(topic string) error {
    r.mu.Lock()
    defer r.mu.Unlock()

    if cancel, ok := r.subs[topic]; ok {
        cancel()
        delete(r.subs, topic)
    }
    return nil
}

func (r *RedisBroker) Health(ctx context.Context) error {
    return r.client.Ping(ctx).Err()
}

func (r *RedisBroker) Close() error {
    r.mu.Lock()
    defer r.mu.Unlock()

    // Cancel all subscriptions
    for _, cancel := range r.subs {
        cancel()
    }

    return r.client.Close()
}
```

**Redis Pub/Sub Limitations:**

| Feature | Redis Pub/Sub | Redis Streams (Alternative) |
|---------|--------------|----------------------------|
| Message Persistence | ❌ No | ✅ Yes |
| Consumer Groups | ❌ No | ✅ Yes |
| Ack/Nack | ❌ No | ✅ Yes |
| Message Replay | ❌ No | ✅ Yes |
| At-least-once Delivery | ❌ No | ✅ Yes |

> **Note:** For production with Redis, consider using **Redis Streams** instead of Pub/Sub for reliable message delivery. Redis Pub/Sub is fire-and-forget.

#### Event Publisher (Uses Broker Interface)

```go
// internal/pkg/event/publisher.go
package event

import (
    "context"
    "encoding/json"
    "time"

    "github.com/google/uuid"

    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/pkg/broker"
)

// Publisher defines the interface for publishing domain events
type Publisher interface {
    Publish(ctx context.Context, event *entity.DomainEvent) error
}

// Subscriber defines the interface for subscribing to events
type Subscriber interface {
    Subscribe(eventType string, handler EventHandler) error
}

// EventHandler processes an event
type EventHandler func(ctx context.Context, event *entity.DomainEvent) error

// EventBus combines Publisher and Subscriber
type EventBus interface {
    Publisher
    Subscriber
}

// eventPublisher implements Publisher using the broker abstraction
type eventPublisher struct {
    broker broker.Broker
}

// NewEventPublisher creates a new event publisher
func NewEventPublisher(b broker.Broker) Publisher {
    return &eventPublisher{broker: b}
}


func (p *eventPublisher) Publish(ctx context.Context, event *entity.DomainEvent) error {
    payload, err := json.Marshal(event)
    if err != nil {
        return err
    }

    msg := &broker.Message{
        ID:          uuid.New().String(),
        Topic:       event.EventType, // e.g., "order.created"
        Key:         fmt.Sprintf("%d", event.AggregateID), // For Kafka partitioning
        Payload:     payload,
        Timestamp:   time.Now().Unix(),
        ContentType: "application/json",
        Headers: map[string]string{
            "aggregate_type": event.AggregateType,
            "event_version":  fmt.Sprintf("%d", event.Version),
        },
    }

    return p.broker.Publish(ctx, msg)
}
```

#### Configuration Example

```yaml
# config/config.yaml

# Option 1: RabbitMQ
broker:
  type: rabbitmq
  rabbitmq:
    host: localhost
    port: 5672
    user: guest
    password: guest
    vhost: /

# Option 2: Kafka
# broker:
#   type: kafka
#   kafka:
#     brokers:
#       - localhost:9092
#       - localhost:9093
#     client_id: nexora-api
#     consumer_group: nexora-consumers
#     sasl:
#       enabled: false

# Option 3: NATS
# broker:
#   type: nats
#   nats:
#     url: nats://localhost:4222
#     cluster_id: nexora-cluster
#     client_id: nexora-api
```

#### Updated Application Bootstrap

```go
// cmd/api/main.go

// Initialize broker (pluggable - RabbitMQ, Kafka, NATS, Redis)
messageBroker, err := broker.NewBroker(cfg.Broker, logger)
if err != nil {
    logger.Fatal("Failed to connect to message broker", zap.Error(err))
}
defer messageBroker.Close()

// Initialize event publisher using broker abstraction
eventPublisher := event.NewEventPublisher(messageBroker)

// Use cases only depend on Publisher interface, not specific broker
salesUseCase := sales.NewSalesUseCase(
    salesRepo,
    productRepo,
    eventRepo,
    txManager,
    eventPublisher,  // Uses broker.Broker under the hood
)
```

### 6. Outbox Worker (Background Processor)

```go
// internal/infrastructure/worker/outbox_worker.go
package worker

import (
    "context"
    "time"

    "go.uber.org/zap"

    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/domain/repository"
    "github.com/your-org/nexora/internal/pkg/event"
)

type OutboxWorker struct {
    eventRepo  repository.EventRepository
    publisher  event.Publisher
    logger     *zap.Logger
    batchSize  int
    pollInterval time.Duration
    maxRetries int
    stopCh     chan struct{}
}

func NewOutboxWorker(
    eventRepo repository.EventRepository,
    publisher event.Publisher,
    logger *zap.Logger,
) *OutboxWorker {

    return &OutboxWorker{
        eventRepo:    eventRepo,
        publisher:    publisher,
        logger:       logger,
        batchSize:    100,
        pollInterval: 1 * time.Second,
        maxRetries:   5,
        stopCh:       make(chan struct{}),
    }
}

func (w *OutboxWorker) Start(ctx context.Context) {
    w.logger.Info("Starting outbox worker")

    ticker := time.NewTicker(w.pollInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            w.logger.Info("Outbox worker stopped by context")
            return
        case <-w.stopCh:
            w.logger.Info("Outbox worker stopped")
            return
        case <-ticker.C:
            w.processOutbox(ctx)
        }
    }
}

func (w *OutboxWorker) Stop() {
    close(w.stopCh)
}

func (w *OutboxWorker) processOutbox(ctx context.Context) {
    // Get pending outbox entries
    entries, err := w.eventRepo.GetPendingOutbox(ctx, w.batchSize)
    if err != nil {
        w.logger.Error("Failed to get pending outbox entries", zap.Error(err))
        return
    }

    for _, entry := range entries {
        if entry.RetryCount >= w.maxRetries {
            w.logger.Warn("Outbox entry exceeded max retries",
                zap.Int64("id", entry.ID),
                zap.String("event_type", entry.EventType),
            )
            _ = w.eventRepo.MarkOutboxFailed(ctx, entry.ID, "exceeded max retries")
            continue
        }

        // Create domain event from outbox entry
        event := &entity.DomainEvent{
            ID:        entry.EventID,
            EventType: entry.EventType,
        }

        // Publish to message broker
        if err := w.publisher.Publish(ctx, event); err != nil {
            w.logger.Error("Failed to publish event",
                zap.Int64("outbox_id", entry.ID),
                zap.Error(err),
            )
            _ = w.eventRepo.IncrementOutboxRetry(ctx, entry.ID)
            continue
        }

        // Mark as sent
        if err := w.eventRepo.MarkOutboxSent(ctx, entry.ID); err != nil {
            w.logger.Error("Failed to mark outbox as sent", zap.Error(err))
        }

        w.logger.Debug("Event published successfully",
            zap.Int64("outbox_id", entry.ID),
            zap.String("event_type", entry.EventType),
        )
    }
}
```

### 7. Logger Middleware

```go
// internal/delivery/http/middleware/logger.go
package middleware

import (
    "time"

    "github.com/labstack/echo/v4"
    "go.uber.org/zap"
)

func Logger(logger *zap.Logger) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            start := time.Now()

            // Process request
            err := next(c)

            // Log after request
            latency := time.Since(start)
            req := c.Request()
            res := c.Response()

            fields := []zap.Field{
                zap.String("method", req.Method),
                zap.String("uri", req.RequestURI),
                zap.Int("status", res.Status),
                zap.Duration("latency", latency),
                zap.String("ip", c.RealIP()),
                zap.String("user_agent", req.UserAgent()),
                zap.String("request_id", res.Header().Get(echo.HeaderXRequestID)),
            }

            // Add user ID if authenticated
            if userID, ok := c.Get("user_id").(int64); ok {
                fields = append(fields, zap.Int64("user_id", userID))
            }

            if err != nil {
                fields = append(fields, zap.Error(err))
                logger.Error("Request failed", fields...)
            } else if res.Status >= 500 {
                logger.Error("Server error", fields...)
            } else if res.Status >= 400 {
                logger.Warn("Client error", fields...)
            } else {
                logger.Info("Request completed", fields...)
            }

            return err
        }
    }
}
```

### 8. Error Types

```go
// internal/pkg/errs/errors.go
package errs

import "net/http"

type AppError struct {
    HTTPCode int    `json:"-"`
    Code     string `json:"code"`
    Message  string `json:"message"`
}

func (e *AppError) Error() string {
    return e.Message
}

func NewValidationError(field, message string) *AppError {
    return &AppError{
        HTTPCode: http.StatusBadRequest,
        Code:     "VALIDATION_ERROR",
        Message:  field + ": " + message,
    }
}

func NewUnauthorizedError(message string) *AppError {
    return &AppError{
        HTTPCode: http.StatusUnauthorized,
        Code:     "UNAUTHORIZED",
        Message:  message,
    }
}

func NewForbiddenError(message string) *AppError {
    return &AppError{
        HTTPCode: http.StatusForbidden,
        Code:     "FORBIDDEN",
        Message:  message,
    }
}

func NewNotFoundError(resource string) *AppError {
    return &AppError{
        HTTPCode: http.StatusNotFound,
        Code:     "NOT_FOUND",
        Message:  resource + " not found",
    }
}

func NewConflictError(message string) *AppError {
    return &AppError{
        HTTPCode: http.StatusConflict,
        Code:     "CONFLICT",
        Message:  message,
    }
}

func NewInternalError(message string) *AppError {
    return &AppError{
        HTTPCode: http.StatusInternalServerError,
        Code:     "INTERNAL_ERROR",
        Message:  message,
    }
}
```

### 9. JWT Service

```go
// internal/pkg/jwt/jwt.go
package jwt

import (
    "fmt"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"

    "github.com/your-org/nexora/config"
)

type JWTService interface {
    GenerateAccessToken(userID int64, email string, outletID int64, permissions map[string][]string) (string, error)
    GenerateRefreshToken(userID int64) (string, error)
    ValidateToken(tokenString string) (*Claims, error)
}

type Claims struct {
    UserID      int64               `json:"user_id"`
    Email       string              `json:"email"`
    OutletID    int64               `json:"outlet_id"`
    Permissions map[string][]string `json:"permissions"`
    jwt.RegisteredClaims
}

type jwtService struct {
    config config.JWTConfig
}

func NewJWTService(cfg config.JWTConfig) JWTService {
    return &jwtService{config: cfg}
}

func (j *jwtService) GenerateAccessToken(userID int64, email string, outletID int64, permissions map[string][]string) (string, error) {
    claims := &Claims{
        UserID:      userID,
        Email:       email,
        OutletID:    outletID,
        Permissions: permissions,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.config.AccessTokenTTL)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
            Issuer:    j.config.Issuer,
            Subject:   fmt.Sprintf("%d", userID),
            ID:        uuid.New().String(),
        },
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(j.config.SecretKey))
}

func (j *jwtService) GenerateRefreshToken(userID int64) (string, error) {
    claims := &jwt.RegisteredClaims{
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.config.RefreshTokenTTL)),
        IssuedAt:  jwt.NewNumericDate(time.Now()),
        Subject:   fmt.Sprintf("%d", userID),
        ID:        uuid.New().String(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(j.config.SecretKey))
}

func (j *jwtService) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(j.config.SecretKey), nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, fmt.Errorf("invalid token")
}
```

### 10. Validation Helper

```go
// internal/delivery/http/validator.go
package http

import (
    "fmt"
    "strings"

    "github.com/go-playground/validator/v10"
    "github.com/labstack/echo/v4"
)

type CustomValidator struct {
    validator *validator.Validate
}

func NewValidator() *CustomValidator {
    v := validator.New()
    
    // Register custom validations
    v.RegisterValidation("phone", validatePhone)
    v.RegisterValidation("sku", validateSKU)
    
    return &CustomValidator{validator: v}
}

func (cv *CustomValidator) Validate(i interface{}) error {
    if err := cv.validator.Struct(i); err != nil {
        return echo.NewHTTPError(400, formatValidationErrors(err))
    }
    return nil
}

func validatePhone(fl validator.FieldLevel) bool {
    phone := fl.Field().String()
    return len(phone) >= 10 && len(phone) <= 15
}

func validateSKU(fl validator.FieldLevel) bool {
    sku := fl.Field().String()
    return len(sku) >= 3 && len(sku) <= 50
}

func formatValidationErrors(err error) map[string]interface{} {
    errors := make(map[string]string)
    
    if validationErrors, ok := err.(validator.ValidationErrors); ok {
        for _, e := range validationErrors {
            field := strings.ToLower(e.Field())
            switch e.Tag() {
            case "required":
                errors[field] = fmt.Sprintf("%s is required", field)
            case "email":
                errors[field] = fmt.Sprintf("%s must be a valid email", field)
            case "min":
                errors[field] = fmt.Sprintf("%s must be at least %s characters", field, e.Param())
            case "max":
                errors[field] = fmt.Sprintf("%s must be at most %s characters", field, e.Param())
            default:
                errors[field] = fmt.Sprintf("%s is invalid", field)
            }
        }
    }
    
    return map[string]interface{}{
        "code":    "VALIDATION_ERROR",
        "message": "Validation failed",
        "details": errors,
    }
}
```

## Application Bootstrap

```go
// cmd/api/main.go
package main

import (
    "context"
    "fmt"
    "os"
    "os/signal"
    "syscall"
    "time"

    "github.com/labstack/echo/v4"
    "go.uber.org/zap"

    "github.com/your-org/nexora/config"
    "github.com/your-org/nexora/internal/delivery/http"
    "github.com/your-org/nexora/internal/delivery/http/handler"
    "github.com/your-org/nexora/internal/infrastructure/cache"
    "github.com/your-org/nexora/internal/infrastructure/database"
    infraBroker "github.com/your-org/nexora/internal/infrastructure/broker"
    "github.com/your-org/nexora/internal/infrastructure/worker"
    "github.com/your-org/nexora/internal/pkg/broker"
    "github.com/your-org/nexora/internal/pkg/event"
    "github.com/your-org/nexora/internal/pkg/jwt"
)

func main() {
    // Load configuration
    cfg, err := config.Load("config/config.yaml")
    if err != nil {
        panic(fmt.Sprintf("Failed to load config: %v", err))
    }

    // Initialize logger
    logger, _ := zap.NewProduction()
    if cfg.App.Debug {
        logger, _ = zap.NewDevelopment()
    }
    defer logger.Sync()

    // Initialize database
    db, err := database.NewPostgresDB(cfg.Database, logger)
    if err != nil {
        logger.Fatal("Failed to connect to database", zap.Error(err))
    }

    // Initialize Redis
    redisCache, err := cache.NewRedisCache(cfg.Redis, logger)
    if err != nil {
        logger.Fatal("Failed to connect to Redis", zap.Error(err))
    }
    defer redisCache.Close()

    // ============================================================
    // Initialize Message Broker (Pluggable - RabbitMQ/Kafka/NATS)
    // ============================================================
    // The broker is created via factory pattern based on config
    // Change cfg.Broker.Type to switch brokers without code changes
    messageBroker, err := broker.NewBroker(broker.Config{
        Type:     broker.BrokerType(cfg.Broker.Type),
        RabbitMQ: broker.RabbitMQConfig(cfg.Broker.RabbitMQ),
        Kafka:    broker.KafkaConfig(cfg.Broker.Kafka),
        NATS:     broker.NATSConfig(cfg.Broker.NATS),
    }, logger)
    if err != nil {
        logger.Fatal("Failed to connect to message broker", 
            zap.String("type", cfg.Broker.Type),
            zap.Error(err),
        )
    }
    defer messageBroker.Close()

    logger.Info("Connected to message broker", zap.String("type", cfg.Broker.Type))

    // Initialize event publisher (uses broker abstraction)
    eventPublisher := event.NewEventPublisher(messageBroker)

    // Initialize services
    txManager := database.NewTransactionManager(db)
    jwtService := jwt.NewJWTService(cfg.JWT)

    // Initialize repositories
    // userRepo := repository.NewUserRepository(db)
    // productRepo := repository.NewProductRepository(db)
    // salesRepo := repository.NewSalesOrderRepository(db)
    // eventRepo := repository.NewEventRepository(db)
    // ... more repositories

    // Initialize use cases (depend on event.Publisher interface, not specific broker)
    // authUseCase := auth.NewAuthUseCase(userRepo, jwtService, ...)
    // productUseCase := product.NewProductUseCase(productRepo, ...)
    // salesUseCase := sales.NewSalesUseCase(salesRepo, productRepo, eventRepo, txManager, eventPublisher)
    // ... more use cases

    // Initialize handlers
    // authHandler := handler.NewAuthHandler(authUseCase)
    // productHandler := handler.NewProductHandler(productUseCase)
    // salesHandler := handler.NewSalesHandler(salesUseCase)
    // ... more handlers

    // Start outbox worker (background)
    // outboxWorker := worker.NewOutboxWorker(eventRepo, eventPublisher, logger)
    // go outboxWorker.Start(context.Background())

    // Initialize Echo
    e := echo.New()
    e.HideBanner = true

    // Setup routes
    // http.NewRouter(e, authHandler, productHandler, salesHandler, ..., jwtService)

    // Start server
    go func() {
        addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
        logger.Info("Starting server", zap.String("address", addr))
        if err := e.Start(addr); err != nil {
            logger.Info("Server stopped", zap.Error(err))
        }
    }()

    // Graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    logger.Info("Shutting down server...")

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    if err := e.Shutdown(ctx); err != nil {
        logger.Fatal("Server forced to shutdown", zap.Error(err))
    }

    logger.Info("Server exited properly")
}
```

## Repository Implementations

### 1. User Repository

```go
// internal/infrastructure/repository/user_repository_impl.go
package repository

import (
    "context"

    "gorm.io/gorm"

    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/domain/repository"
    "github.com/your-org/nexora/internal/infrastructure/database"
)

type userRepository struct {
    db *gorm.DB
}

func NewUserRepository(db *gorm.DB) repository.UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) GetByID(ctx context.Context, id int64) (*entity.User, error) {
    db := database.GetTx(ctx, r.db)
    var user entity.User
    err := db.WithContext(ctx).First(&user, id).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
    db := database.GetTx(ctx, r.db)
    var user entity.User
    err := db.WithContext(ctx).Where("email = ?", email).First(&user).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *userRepository) GetWithRoles(ctx context.Context, id int64) (*entity.User, error) {
    db := database.GetTx(ctx, r.db)
    var user entity.User
    err := db.WithContext(ctx).
        Preload("UserRoles", func(db *gorm.DB) *gorm.DB {
            return db.Where("expires_at IS NULL OR expires_at > NOW()")
        }).
        Preload("UserRoles.Role").
        Preload("UserRoles.Role.Permissions").
        Preload("UserRoles.Outlet").
        Preload("UserOutlets").
        Preload("UserOutlets.Outlet").
        First(&user, id).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *userRepository) GetWithRolesForOutlet(ctx context.Context, id int64, outletID int64) (*entity.User, error) {
    db := database.GetTx(ctx, r.db)
    var user entity.User
    err := db.WithContext(ctx).
        Preload("UserRoles", "outlet_id = ? OR outlet_id IS NULL", outletID).
        Preload("UserRoles.Role").
        Preload("UserRoles.Role.Permissions").
        First(&user, id).Error
    if err != nil {
        return nil, err
    }
    return &user, nil
}

func (r *userRepository) List(ctx context.Context, filter repository.UserFilter) ([]entity.User, int64, error) {
    db := database.GetTx(ctx, r.db)
    var users []entity.User
    var total int64

    query := db.WithContext(ctx).Model(&entity.User{})

    if filter.Search != "" {
        search := "%" + filter.Search + "%"
        query = query.Where("full_name ILIKE ? OR email ILIKE ?", search, search)
    }
    if filter.Status != nil {
        query = query.Where("status = ?", *filter.Status)
    }
    if filter.OutletID != nil {
        query = query.Joins("JOIN user_outlets ON user_outlets.user_id = users.id").
            Where("user_outlets.outlet_id = ?", *filter.OutletID)
    }

    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    offset := (filter.Page - 1) * filter.PerPage
    err := query.Offset(offset).Limit(filter.PerPage).Find(&users).Error
    return users, total, err
}

func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Delete(&entity.User{}, id).Error
}

func (r *userRepository) AssignRole(ctx context.Context, userRole *entity.UserRole) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Create(userRole).Error
}

func (r *userRepository) RemoveRole(ctx context.Context, userID, roleID int64, outletID *int64) error {
    db := database.GetTx(ctx, r.db)
    query := db.WithContext(ctx).
        Where("user_id = ? AND role_id = ?", userID, roleID)
    if outletID != nil {
        query = query.Where("outlet_id = ?", *outletID)
    } else {
        query = query.Where("outlet_id IS NULL")
    }
    return query.Delete(&entity.UserRole{}).Error
}

func (r *userRepository) GetUserRoles(ctx context.Context, userID int64) ([]entity.UserRole, error) {
    db := database.GetTx(ctx, r.db)
    var roles []entity.UserRole
    err := db.WithContext(ctx).
        Where("user_id = ?", userID).
        Preload("Role").
        Preload("Outlet").
        Find(&roles).Error
    return roles, err
}
```

### 2. Event Repository

```go
// internal/infrastructure/repository/event_repository_impl.go
package repository

import (
    "context"
    "time"

    "gorm.io/gorm"

    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/domain/repository"
    "github.com/your-org/nexora/internal/infrastructure/database"
)

type eventRepository struct {
    db *gorm.DB
}

func NewEventRepository(db *gorm.DB) repository.EventRepository {
    return &eventRepository{db: db}
}

func (r *eventRepository) SaveEvent(ctx context.Context, event *entity.DomainEvent) error {
    db := database.GetTx(ctx, r.db)
    event.CreatedAt = time.Now()
    return db.WithContext(ctx).Create(event).Error
}

func (r *eventRepository) SaveEventWithOutbox(ctx context.Context, event *entity.DomainEvent, destination string) error {
    db := database.GetTx(ctx, r.db)

    // Save domain event
    event.CreatedAt = time.Now()
    if err := db.WithContext(ctx).Create(event).Error; err != nil {
        return err
    }

    // Create outbox entry
    outbox := &entity.EventOutbox{
        EventID:     event.ID,
        EventType:   event.EventType,
        Destination: destination,
        Status:      entity.OutboxStatusPending,
        RetryCount:  0,
        ScheduledAt: time.Now(),
        CreatedAt:   time.Now(),
    }

    return db.WithContext(ctx).Create(outbox).Error
}

func (r *eventRepository) GetPendingOutbox(ctx context.Context, limit int) ([]entity.EventOutbox, error) {
    var entries []entity.EventOutbox
    err := r.db.WithContext(ctx).
        Where("status = ? AND scheduled_at <= ?", entity.OutboxStatusPending, time.Now()).
        Order("scheduled_at ASC").
        Limit(limit).
        Find(&entries).Error
    return entries, err
}

func (r *eventRepository) MarkOutboxSent(ctx context.Context, id int64) error {
    now := time.Now()
    return r.db.WithContext(ctx).
        Model(&entity.EventOutbox{}).
        Where("id = ?", id).
        Updates(map[string]interface{}{
            "status":  entity.OutboxStatusSent,
            "sent_at": now,
        }).Error
}

func (r *eventRepository) MarkOutboxFailed(ctx context.Context, id int64, errMsg string) error {
    return r.db.WithContext(ctx).
        Model(&entity.EventOutbox{}).
        Where("id = ?", id).
        Updates(map[string]interface{}{
            "status":        entity.OutboxStatusFailed,
            "error_message": errMsg,
        }).Error
}

func (r *eventRepository) IncrementOutboxRetry(ctx context.Context, id int64) error {
    return r.db.WithContext(ctx).
        Model(&entity.EventOutbox{}).
        Where("id = ?", id).
        UpdateColumn("retry_count", gorm.Expr("retry_count + 1")).Error
}
```

### 3. Product Repository

```go
// internal/infrastructure/repository/product_repository_impl.go
package repository

import (
    "context"

    "gorm.io/gorm"

    "github.com/your-org/nexora/internal/domain/entity"
    "github.com/your-org/nexora/internal/domain/repository"
    "github.com/your-org/nexora/internal/infrastructure/database"
)

type productRepository struct {
    db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repository.ProductRepository {
    return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, product *entity.Product) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Create(product).Error
}

func (r *productRepository) GetByID(ctx context.Context, id int64) (*entity.Product, error) {
    db := database.GetTx(ctx, r.db)
    var product entity.Product
    err := db.WithContext(ctx).
        Preload("Category").
        Preload("Variants").
        First(&product, id).Error
    if err != nil {
        return nil, err
    }
    return &product, nil
}

func (r *productRepository) GetBySKU(ctx context.Context, sku string) (*entity.Product, error) {
    db := database.GetTx(ctx, r.db)
    var product entity.Product
    err := db.WithContext(ctx).Where("sku = ?", sku).First(&product).Error
    if err != nil {
        return nil, err
    }
    return &product, nil
}

func (r *productRepository) GetByBarcode(ctx context.Context, barcode string) (*entity.Product, error) {
    db := database.GetTx(ctx, r.db)
    var product entity.Product
    err := db.WithContext(ctx).Where("barcode = ?", barcode).First(&product).Error
    if err != nil {
        return nil, err
    }
    return &product, nil
}

func (r *productRepository) List(ctx context.Context, filter repository.ProductFilter) ([]entity.Product, int64, error) {
    db := database.GetTx(ctx, r.db)
    var products []entity.Product
    var total int64

    query := db.WithContext(ctx).Model(&entity.Product{})

    if filter.Search != "" {
        search := "%" + filter.Search + "%"
        query = query.Where("name ILIKE ? OR sku ILIKE ? OR barcode ILIKE ?", search, search, search)
    }
    if filter.CategoryID != nil {
        query = query.Where("category_id = ?", *filter.CategoryID)
    }
    if filter.IsActive != nil {
        query = query.Where("is_active = ?", *filter.IsActive)
    }

    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    // Sorting
    if filter.SortBy != "" {
        order := filter.SortBy
        if filter.SortOrder == "desc" {
            order += " DESC"
        }
        query = query.Order(order)
    } else {
        query = query.Order("created_at DESC")
    }

    offset := (filter.Page - 1) * filter.PerPage
    err := query.
        Preload("Category").
        Offset(offset).
        Limit(filter.PerPage).
        Find(&products).Error
    return products, total, err
}

func (r *productRepository) Update(ctx context.Context, product *entity.Product) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Save(product).Error
}

func (r *productRepository) Delete(ctx context.Context, id int64) error {
    db := database.GetTx(ctx, r.db)
    return db.WithContext(ctx).Delete(&entity.Product{}, id).Error
}
```

