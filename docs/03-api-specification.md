# API Specification

## Overview

RESTful API following OpenAPI 3.0 standards with JSON payloads.

## Base URL

```
Production: https://api.nexora.com/v1
Staging:    https://api-staging.nexora.com/v1
Local:      http://localhost:8080/v1
```

## Authentication

### JWT Bearer Token

```http
Authorization: Bearer <access_token>
```

### Token Endpoints

#### POST /auth/login

Login and get access token.

**Request:**
```json
{
  "email": "cashier@example.com",
  "password": "secret123"
}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 3600,
    "user": {
      "id": 1,
      "full_name": "John Doe",
      "email": "cashier@example.com",
      "roles": ["cashier", "inventory"],
      "active_outlet": {
        "id": 1,
        "name": "Store Jakarta"
      },
      "available_outlets": [
        {"id": 1, "name": "Store Jakarta", "roles": ["cashier", "inventory"], "is_primary": true},
        {"id": 2, "name": "Store Bandung", "roles": ["cashier"], "is_primary": false}
      ]
    }
  }
}
```

#### POST /auth/refresh

Refresh access token.

**Request:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

#### POST /auth/switch-outlet

Switch to a different outlet (for multi-outlet users). Generates new access token with permissions for the selected outlet.

**Request:**
```json
{
  "outlet_id": 2
}
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "token_type": "Bearer",
    "expires_in": 3600
  }
}
```

**Error (403):**
```json
{
  "success": false,
  "error": {
    "code": "FORBIDDEN",
    "message": "No access to this outlet"
  }
}
```

#### POST /auth/logout

Invalidate tokens.

---

## Response Format

### Success Response

```json
{
  "success": true,
  "data": { },
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 150,
    "total_pages": 8
  }
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input data",
    "details": [
      {
        "field": "email",
        "message": "Email is required"
      }
    ]
  }
}
```

### HTTP Status Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 201 | Created |
| 204 | No Content |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 409 | Conflict |
| 422 | Unprocessable Entity |
| 429 | Too Many Requests |
| 500 | Internal Server Error |

---

## API Endpoints

### Products

#### GET /products

List products with pagination and filters.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number (default: 1) |
| per_page | int | Items per page (default: 20, max: 100) |
| search | string | Search by name or SKU |
| category_id | int | Filter by category |
| is_active | bool | Filter by status |
| sort | string | Sort field (name, price, created_at) |
| order | string | Sort order (asc, desc) |

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "sku": "PRD-001",
      "barcode": "8991234567890",
      "name": "Kopi Susu",
      "description": "Kopi dengan susu segar",
      "base_price": 25000,
      "cost_price": 15000,
      "unit": "cup",
      "category": {
        "id": 1,
        "name": "Beverages"
      },
      "variants": [
        {
          "id": 1,
          "sku": "PRD-001-L",
          "variant_name": "Large",
          "price_adjustment": 5000
        }
      ],
      "images": [
        {
          "id": 1,
          "url": "https://storage.example.com/products/kopi-susu.jpg",
          "is_primary": true
        }
      ],
      "is_active": true,
      "created_at": "2026-01-15T10:30:00Z"
    }
  ],
  "meta": {
    "page": 1,
    "per_page": 20,
    "total": 150
  }
}
```

#### POST /products

Create a new product.

**Request:**
```json
{
  "sku": "PRD-002",
  "barcode": "8991234567891",
  "name": "Americano",
  "description": "Espresso with hot water",
  "category_id": 1,
  "base_price": 22000,
  "cost_price": 12000,
  "unit": "cup",
  "track_inventory": true,
  "variants": [
    {
      "sku": "PRD-002-S",
      "variant_name": "Small",
      "price_adjustment": -3000
    },
    {
      "sku": "PRD-002-L",
      "variant_name": "Large",
      "price_adjustment": 5000
    }
  ]
}
```

#### GET /products/{id}

Get product detail.

#### PUT /products/{id}

Update product.

#### DELETE /products/{id}

Soft delete product.

---

### Inventory

#### GET /inventory

List inventory by outlet.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| outlet_id | int | Filter by outlet (required for non-admin) |
| low_stock | bool | Show only low stock items |
| product_id | int | Filter by product |

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": 1,
      "outlet": {
        "id": 1,
        "name": "Store Jakarta"
      },
      "product": {
        "id": 1,
        "sku": "PRD-001",
        "name": "Kopi Susu"
      },
      "qty_on_hand": 50,
      "qty_reserved": 5,
      "qty_available": 45,
      "reorder_level": 20,
      "reorder_qty": 100,
      "is_low_stock": false,
      "last_count_at": "2026-03-25T08:00:00Z"
    }
  ]
}
```

#### POST /inventory/adjust

Manual stock adjustment.

**Request:**
```json
{
  "outlet_id": 1,
  "product_id": 1,
  "adjustment_type": "IN_ADJUSTMENT",
  "qty": 10,
  "notes": "Stock count correction"
}
```

#### POST /inventory/transfer

Transfer stock between outlets.

**Request:**
```json
{
  "from_outlet_id": 1,
  "to_outlet_id": 2,
  "items": [
    {
      "product_id": 1,
      "qty": 20
    },
    {
      "product_id": 2,
      "qty": 15
    }
  ],
  "notes": "Weekly transfer"
}
```

---

### Sales

#### POST /sales/orders

Create new sales order (POS transaction).

**Request:**
```json
{
  "outlet_id": 1,
  "customer_id": 1,
  "order_type": "dine_in",
  "items": [
    {
      "product_id": 1,
      "variant_id": null,
      "qty": 2,
      "unit_price": 25000,
      "discount_amount": 0,
      "notes": "Less sugar"
    },
    {
      "product_id": 3,
      "variant_id": 5,
      "qty": 1,
      "unit_price": 35000,
      "discount_amount": 5000,
      "notes": ""
    }
  ],
  "discounts": [
    {
      "promotion_id": 1,
      "discount_name": "Weekend Promo",
      "discount_type": "percentage",
      "discount_value": 10,
      "discount_amount": 8000
    }
  ],
  "payments": [
    {
      "payment_method": "cash",
      "amount": 80000
    }
  ],
  "notes": "Table 5"
}
```

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": 1234,
    "order_no": "JKT01-20260329-00001",
    "order_type": "dine_in",
    "status": "completed",
    "order_time": "2026-03-29T14:35:00Z",
    "subtotal": 85000,
    "discount_total": 13000,
    "tax_total": 7200,
    "service_charge": 0,
    "grand_total": 79200,
    "amount_paid": 80000,
    "change_amount": 800,
    "customer": {
      "id": 1,
      "name": "Jane Smith",
      "loyalty_points": 1079
    },
    "items": [...],
    "payments": [...],
    "receipt_url": "https://api.nexora.com/receipts/JKT01-20260329-00001.pdf"
  }
}
```

#### GET /sales/orders

List sales orders.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| outlet_id | int | Filter by outlet |
| status | string | pending, completed, void, refunded |
| start_date | date | Filter from date (YYYY-MM-DD) |
| end_date | date | Filter to date |
| customer_id | int | Filter by customer |
| user_id | int | Filter by cashier |

#### GET /sales/orders/{id}

Get order detail.

#### POST /sales/orders/{id}/void

Void an order.

**Request:**
```json
{
  "reason": "Customer cancelled order",
  "refund_method": "cash"
}
```

#### POST /sales/orders/{id}/refund

Partial or full refund.

**Request:**
```json
{
  "items": [
    {
      "sales_order_item_id": 1,
      "qty": 1,
      "reason": "Wrong order"
    }
  ],
  "refund_method": "original"
}
```

---

### Customers

#### GET /customers

List customers.

#### POST /customers

Create customer.

**Request:**
```json
{
  "name": "John Doe",
  "phone": "+6281234567890",
  "email": "john@example.com",
  "address": "Jl. Sudirman No. 1",
  "birth_date": "1990-05-15",
  "gender": "male"
}
```

#### GET /customers/{id}

Get customer detail with transaction history.

#### PUT /customers/{id}

Update customer.

#### POST /customers/{id}/points/redeem

Redeem loyalty points.

**Request:**
```json
{
  "points": 100,
  "sales_order_id": 1234
}
```

---

### Reports

#### GET /reports/sales/summary

Sales summary report.

**Query Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| outlet_id | int | Filter by outlet |
| start_date | date | Start date (required) |
| end_date | date | End date (required) |
| group_by | string | day, week, month |

**Response (200):**
```json
{
  "success": true,
  "data": {
    "summary": {
      "total_transactions": 1250,
      "total_revenue": 125000000,
      "total_discount": 5000000,
      "total_tax": 11250000,
      "net_revenue": 119750000,
      "avg_transaction_value": 100000
    },
    "by_period": [
      {
        "date": "2026-03-29",
        "transactions": 45,
        "revenue": 4500000
      }
    ],
    "by_payment_method": [
      {
        "method": "cash",
        "count": 800,
        "amount": 75000000
      },
      {
        "method": "qris",
        "count": 350,
        "amount": 40000000
      }
    ],
    "top_products": [
      {
        "product_id": 1,
        "name": "Kopi Susu",
        "qty_sold": 520,
        "revenue": 13000000
      }
    ]
  }
}
```

#### GET /reports/inventory

Inventory report.

#### GET /reports/products/performance

Product performance report.

#### POST /reports/export

Export report to Excel/PDF.

**Request:**
```json
{
  "report_type": "sales_summary",
  "format": "xlsx",
  "filters": {
    "outlet_id": 1,
    "start_date": "2026-03-01",
    "end_date": "2026-03-31"
  }
}
```

**Response (202):**
```json
{
  "success": true,
  "data": {
    "job_id": "rpt-abc123",
    "status": "processing",
    "estimated_time": 30
  }
}
```

#### GET /reports/export/{job_id}

Check export status and download.

---

### Purchase Orders

#### GET /purchase-orders

List purchase orders.

#### POST /purchase-orders

Create purchase order.

**Request:**
```json
{
  "supplier_id": 1,
  "outlet_id": 1,
  "expected_date": "2026-04-05",
  "items": [
    {
      "product_id": 1,
      "qty": 100,
      "unit_cost": 15000
    }
  ],
  "notes": "Monthly restocking"
}
```

#### PUT /purchase-orders/{id}

Update purchase order (only if status is draft).

#### POST /purchase-orders/{id}/receive

Receive goods from purchase order.

**Request:**
```json
{
  "items": [
    {
      "purchase_order_item_id": 1,
      "qty_received": 95,
      "notes": "5 units damaged"
    }
  ]
}
```

---

## Webhooks

### Available Events

| Event | Description |
|-------|-------------|
| order.created | New order completed |
| order.voided | Order voided |
| order.refunded | Refund processed |
| inventory.low_stock | Stock below reorder level |
| customer.created | New customer registered |

### Webhook Payload

```json
{
  "event": "order.created",
  "timestamp": "2026-03-29T14:35:00Z",
  "data": {
    "order_id": 1234,
    "order_no": "JKT01-20260329-00001",
    "grand_total": 79200
  },
  "signature": "sha256=abc123..."
}
```

---

## Rate Limits

| Endpoint Type | Limit |
|---------------|-------|
| Authentication | 10 req/min |
| Read endpoints | 100 req/min |
| Write endpoints | 30 req/min |
| Report exports | 5 req/min |

Rate limit headers:
```http
X-RateLimit-Limit: 100
X-RateLimit-Remaining: 95
X-RateLimit-Reset: 1711723200
```

