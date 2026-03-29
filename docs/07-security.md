# Security Guidelines

## Overview

This document outlines the security measures, best practices, and compliance requirements for Nexora POS System.

## Security Architecture

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                           SECURITY LAYERS                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│  Layer 1: Network Security (WAF, DDoS Protection, VPC)                      │
│  Layer 2: Transport Security (TLS 1.3, HSTS)                                │
│  Layer 3: API Gateway (Rate Limiting, Request Validation)                   │
│  Layer 4: Application Security (JWT Auth, RBAC, Input Validation)           │
│  Layer 5: Data Security (Encryption at Rest, PII Masking)                   │
│  Layer 6: Audit & Monitoring (Logging, Threat Detection)                    │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Authentication

### JWT Token Configuration

Nexora uses JWT tokens for authentication with role and menu information embedded.

```go
// internal/pkg/jwt/jwt.go

// Claims for access token
type Claims struct {
    UserID      int64               `json:"user_id"`
    Email       string              `json:"email"`
    OutletID    int64               `json:"outlet_id"`
    RoleID      int64               `json:"role_id"`
    RoleName    string              `json:"role_name"`
    RoleLevel   int                 `json:"role_level"`
    Permissions map[string][]string `json:"permissions"`
    Menus       []string            `json:"menus"`  // For FE navigation
    jwt.RegisteredClaims
}

// RefreshClaims for refresh token
type RefreshClaims {
    UserID   int64 `json:"user_id"`
    OutletID int64 `json:"outlet_id"`
    jwt.RegisteredClaims
}
```

### Login Response

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 3600,
  "user": { "id": 1, "full_name": "John Doe", "email": "john@example.com" },
  "role": { "id": 5, "name": "cashier", "level": 30 },
  "outlet": { "id": 1, "name": "Main Store" },
  "menus": ["dashboard", "pos", "customers"]
}
```

### Token Configuration

| Setting | Value | Description |
|---------|-------|-------------|
| Access Token TTL | 15 minutes | Short-lived for security |
| Refresh Token TTL | 7 days | Long-lived for convenience |
| Algorithm | HS256 | HMAC with SHA-256 |
| Issuer | nexora | Token issuer identifier |

### Password Security

```go
// internal/pkg/hash/bcrypt.go
const DefaultCost = 12  // bcrypt cost factor

func HashPassword(password string) (string, error) {
    return bcrypt.GenerateFromPassword([]byte(password), DefaultCost)
}

func CheckPassword(password, hash string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
```

| Requirement | Value |
|-------------|-------|
| Minimum Length | 8 characters |
| Must contain | Uppercase, lowercase, number |

## Authorization (RBAC)

### Single Role Per Outlet

Nexora implements **single role per user per outlet**:
- Each user has exactly ONE role at each outlet
- Simplifies permission management
- Avoids role conflicts

```
User: John
├── Outlet: HQ         → Role: Admin
├── Outlet: Store A    → Role: Manager  
└── Outlet: Store B    → Role: Cashier
```

### System Roles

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

### Role-Menu Mapping

Each role has predefined menu access for FE:

| Role | Menus |
|------|-------|
| super_admin | All menus |
| admin | All except roles, outlets, settings |
| manager | dashboard, pos, products, inventory, purchase, sales, customers, reports |
| supervisor | dashboard, pos, products, inventory, sales, customers, reports |
| cashier | dashboard, pos, customers |
| inventory_staff | dashboard, products, inventory, stock operations |
| accountant | dashboard, finance, expenses, cash_management, reports |
| purchasing | dashboard, products, suppliers, PR, PO, GR, inventory |

### Middleware Implementation

```go
// Authentication
func Auth(jwtService jwt.Service) echo.MiddlewareFunc

// Permission-based
func RequirePermission(resource, action string) echo.MiddlewareFunc

// Role-based  
func RequireRole(roles ...string) echo.MiddlewareFunc

// Level-based
func RequireRoleLevel(minLevel int) echo.MiddlewareFunc

// Menu-based (for API endpoints matching menus)
func RequireMenu(menu string) echo.MiddlewareFunc

// Outlet access
func RequireOutletAccess() echo.MiddlewareFunc
```

### Permission Matrix

| Resource | super_admin | admin | manager | supervisor | inventory_staff | cashier |
|----------|:-----------:|:-----:|:-------:|:----------:|:---------------:|:-------:|
| Products - Create | ✅ | ✅ | ✅ | ❌ | ✅ | ❌ |
| Products - Read | ✅ | ✅ | ✅ | ✅ | ✅ | ✅ |
| Products - Update | ✅ | ✅ | ✅ | ❌ | ✅ | ❌ |
| Products - Delete | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| POS - Access | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ |
| Sales - Create | ✅ | ✅ | ✅ | ✅ | ❌ | ✅ |
| Sales - Void | ✅ | ✅ | ✅ | ✅ | ❌ | ❌ |
| Inventory - Adjust | ✅ | ✅ | ✅ | ❌ | ✅ | ❌ |
| Inventory - Transfer | ✅ | ✅ | ✅ | ❌ | ✅ | ❌ |
| Purchase - Create | ✅ | ✅ | ✅ | ❌ | ❌ | ❌ |
| Purchase - Approve | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Reports - View | ✅ | ✅ | ✅ | ✅ | ✅ | ❌ |
| Users - Manage | ✅ | ✅ | ❌ | ❌ | ❌ | ❌ |
| Roles - Manage | ✅ | ❌ | ❌ | ❌ | ❌ | ❌ |

## Input Validation

### Request Validation

```go
// internal/delivery/http/request/product_request.go
package request

import (
    "github.com/go-playground/validator/v10"
)

type CreateProductRequest struct {
    SKU          string   `json:"sku" validate:"required,min=3,max=50,alphanum"`
    Barcode      string   `json:"barcode" validate:"omitempty,min=8,max=20"`
    Name         string   `json:"name" validate:"required,min=2,max=200"`
    Description  string   `json:"description" validate:"omitempty,max=2000"`
    CategoryID   int64    `json:"category_id" validate:"required,gt=0"`
    BasePrice    float64  `json:"base_price" validate:"required,gt=0"`
    CostPrice    float64  `json:"cost_price" validate:"omitempty,gte=0"`
    Unit         string   `json:"unit" validate:"required,oneof=pcs kg liter box pack"`
}

// Custom validators
func RegisterCustomValidators(v *validator.Validate) {
    // No SQL injection characters
    v.RegisterValidation("safe_string", func(fl validator.FieldLevel) bool {
        dangerous := []string{"--", ";", "'", "\"", "/*", "*/", "xp_", "sp_"}
        value := fl.Field().String()
        for _, d := range dangerous {
            if strings.Contains(value, d) {
                return false
            }
        }
        return true
    })
    
    // Phone number format
    v.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
        phone := fl.Field().String()
        matched, _ := regexp.MatchString(`^\+?[1-9]\d{7,14}$`, phone)
        return matched
    })
}
```

### SQL Injection Prevention

```go
// NEVER do this:
query := fmt.Sprintf("SELECT * FROM users WHERE email = '%s'", email)

// ALWAYS use parameterized queries:
db.Where("email = ?", email).First(&user)

// Or with raw SQL:
db.Raw("SELECT * FROM users WHERE email = ?", email).Scan(&user)
```

### XSS Prevention

```go
// internal/pkg/sanitizer/sanitizer.go
package sanitizer

import (
    "github.com/microcosm-cc/bluemonday"
    "html"
)

var policy = bluemonday.StrictPolicy()

// SanitizeHTML removes all HTML tags
func SanitizeHTML(input string) string {
    return policy.Sanitize(input)
}

// EscapeHTML escapes HTML entities
func EscapeHTML(input string) string {
    return html.EscapeString(input)
}

// Use in handler
func (h *ProductHandler) Create(c *gin.Context) {
    var req request.CreateProductRequest
    // ... bind request
    
    // Sanitize user inputs
    req.Name = sanitizer.SanitizeHTML(req.Name)
    req.Description = sanitizer.SanitizeHTML(req.Description)
    
    // ... continue processing
}
```

## Data Protection

### Sensitive Data Handling

```go
// internal/domain/entity/customer.go
package entity

import (
    "encoding/json"
)

type Customer struct {
    ID          int64  `json:"id"`
    Name        string `json:"name"`
    Phone       string `json:"phone"`       // Masked in responses
    Email       string `json:"email"`       // Masked in responses
    // ...
}

// MarshalJSON implements custom JSON marshaling for data masking
func (c *Customer) MarshalJSON() ([]byte, error) {
    type Alias Customer
    return json.Marshal(&struct {
        Phone string `json:"phone"`
        Email string `json:"email"`
        *Alias
    }{
        Phone: maskPhone(c.Phone),
        Email: maskEmail(c.Email),
        Alias: (*Alias)(c),
    })
}

func maskPhone(phone string) string {
    if len(phone) < 8 {
        return "****"
    }
    return phone[:4] + "****" + phone[len(phone)-2:]
}

func maskEmail(email string) string {
    parts := strings.Split(email, "@")
    if len(parts) != 2 {
        return "****"
    }
    if len(parts[0]) <= 2 {
        return "**@" + parts[1]
    }
    return parts[0][:2] + "***@" + parts[1]
}
```

### Database Encryption

```sql
-- Enable encryption for sensitive columns using pgcrypto
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Create encrypted column
ALTER TABLE customers 
ADD COLUMN phone_encrypted BYTEA;

-- Insert encrypted data
INSERT INTO customers (name, phone_encrypted)
VALUES (
    'John Doe',
    pgp_sym_encrypt('+6281234567890', 'encryption_key')
);

-- Query decrypted data
SELECT 
    name,
    pgp_sym_decrypt(phone_encrypted, 'encryption_key') as phone
FROM customers;
```

### Encryption Key Management

```go
// internal/infrastructure/vault/vault.go
package vault

import (
    "github.com/hashicorp/vault/api"
)

type VaultClient struct {
    client *api.Client
}

func NewVaultClient(address, token string) (*VaultClient, error) {
    config := api.DefaultConfig()
    config.Address = address
    
    client, err := api.NewClient(config)
    if err != nil {
        return nil, err
    }
    
    client.SetToken(token)
    
    return &VaultClient{client: client}, nil
}

func (v *VaultClient) GetSecret(path string) (map[string]interface{}, error) {
    secret, err := v.client.Logical().Read(path)
    if err != nil {
        return nil, err
    }
    
    return secret.Data, nil
}

func (v *VaultClient) GetDatabaseCredentials() (string, string, error) {
    data, err := v.GetSecret("database/creds/pos-api")
    if err != nil {
        return "", "", err
    }
    
    return data["username"].(string), data["password"].(string), nil
}
```

## Audit Logging

### Audit Log Implementation

```go
// internal/domain/entity/audit_log.go
package entity

import (
    "encoding/json"
    "time"
)

type AuditLog struct {
    ID         int64           `json:"id"`
    UserID     int64           `json:"user_id"`
    Action     string          `json:"action"`
    EntityType string          `json:"entity_type"`
    EntityID   int64           `json:"entity_id"`
    OldValues  json.RawMessage `json:"old_values"`
    NewValues  json.RawMessage `json:"new_values"`
    IPAddress  string          `json:"ip_address"`
    UserAgent  string          `json:"user_agent"`
    CreatedAt  time.Time       `json:"created_at"`
}

type AuditAction string

const (
    AuditActionCreate AuditAction = "CREATE"
    AuditActionUpdate AuditAction = "UPDATE"
    AuditActionDelete AuditAction = "DELETE"
    AuditActionLogin  AuditAction = "LOGIN"
    AuditActionLogout AuditAction = "LOGOUT"
    AuditActionVoid   AuditAction = "VOID"
    AuditActionRefund AuditAction = "REFUND"
    AuditActionExport AuditAction = "EXPORT"
)
```

```go
// internal/pkg/audit/audit.go
package audit

import (
    "context"
    "encoding/json"
    
    "nexora/internal/domain/entity"
    "nexora/internal/domain/repository"
)

type AuditService struct {
    repo repository.AuditLogRepository
}

func (s *AuditService) Log(ctx context.Context, params LogParams) error {
    oldJSON, _ := json.Marshal(params.OldValues)
    newJSON, _ := json.Marshal(params.NewValues)
    
    log := &entity.AuditLog{
        UserID:     params.UserID,
        Action:     string(params.Action),
        EntityType: params.EntityType,
        EntityID:   params.EntityID,
        OldValues:  oldJSON,
        NewValues:  newJSON,
        IPAddress:  params.IPAddress,
        UserAgent:  params.UserAgent,
    }
    
    return s.repo.Create(ctx, log)
}

// Usage in usecase
func (u *productUseCase) Update(ctx context.Context, id int64, input UpdateProductInput) error {
    // Get old product for audit
    oldProduct, _ := u.productRepo.GetByID(ctx, id)
    
    // Update product
    // ...
    
    // Log audit
    u.auditService.Log(ctx, audit.LogParams{
        UserID:     input.UpdatedBy,
        Action:     entity.AuditActionUpdate,
        EntityType: "product",
        EntityID:   id,
        OldValues:  oldProduct,
        NewValues:  input,
        IPAddress:  input.IPAddress,
        UserAgent:  input.UserAgent,
    })
    
    return nil
}
```

## Security Headers

### HTTP Security Headers

```go
// internal/delivery/http/middleware/security.go
package middleware

import (
    "github.com/gin-gonic/gin"
)

func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Prevent clickjacking
        c.Header("X-Frame-Options", "DENY")
        
        // Prevent MIME type sniffing
        c.Header("X-Content-Type-Options", "nosniff")
        
        // Enable XSS filter
        c.Header("X-XSS-Protection", "1; mode=block")
        
        // Strict Transport Security (1 year)
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
        
        // Content Security Policy
        c.Header("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
        
        // Referrer Policy
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
        
        // Permissions Policy
        c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
        
        c.Next()
    }
}
```

## Rate Limiting

```go
// internal/delivery/http/middleware/rate_limit.go
package middleware

import (
    "net/http"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/redis/go-redis/v9"
    "golang.org/x/time/rate"
)

type RateLimiterConfig struct {
    RequestsPerSecond float64
    Burst             int
}

var limiters = map[string]RateLimiterConfig{
    "auth":    {RequestsPerSecond: 0.5, Burst: 5},   // 5 requests per 10 seconds
    "read":    {RequestsPerSecond: 10, Burst: 50},   // 50 requests per 5 seconds
    "write":   {RequestsPerSecond: 2, Burst: 10},    // 10 requests per 5 seconds
    "export":  {RequestsPerSecond: 0.1, Burst: 2},   // 2 requests per 20 seconds
}

func RateLimit(category string, redis *redis.Client) gin.HandlerFunc {
    config := limiters[category]
    
    return func(c *gin.Context) {
        // Use IP + UserID as key
        key := fmt.Sprintf("rate:%s:%s:%d", 
            category, 
            c.ClientIP(), 
            c.GetInt64("user_id"),
        )
        
        // Check rate limit in Redis
        count, err := redis.Incr(c, key).Result()
        if err != nil {
            c.Next()
            return
        }
        
        if count == 1 {
            redis.Expire(c, key, time.Second)
        }
        
        if count > int64(config.Burst) {
            c.Header("Retry-After", "1")
            c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
                "success": false,
                "error": gin.H{
                    "code":    "RATE_LIMIT_EXCEEDED",
                    "message": "Too many requests, please try again later",
                },
            })
            return
        }
        
        c.Next()
    }
}
```

## Security Checklist

### Development

- [ ] Use parameterized queries (prevent SQL injection)
- [ ] Validate all user inputs
- [ ] Sanitize outputs (prevent XSS)
- [ ] Use secure password hashing (bcrypt)
- [ ] Implement proper error handling (no stack traces in production)
- [ ] Use environment variables for secrets
- [ ] Enable CORS properly

### Deployment

- [ ] Use HTTPS everywhere
- [ ] Enable security headers
- [ ] Configure rate limiting
- [ ] Set up WAF rules
- [ ] Enable database encryption at rest
- [ ] Configure network security groups
- [ ] Set up intrusion detection

### Monitoring

- [ ] Enable audit logging
- [ ] Set up security alerts
- [ ] Monitor failed login attempts
- [ ] Track suspicious activities
- [ ] Regular security scans
- [ ] Dependency vulnerability scanning

### Compliance

- [ ] PCI DSS compliance (for payment data)
- [ ] Data retention policies
- [ ] Privacy policy implementation
- [ ] User consent management
- [ ] Right to deletion (GDPR)

