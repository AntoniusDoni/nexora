# Database Design & ERD

## Overview

The database uses PostgreSQL with a normalized relational schema designed for data integrity, performance, and scalability. The schema is **ERP-ready** with proper RBAC (Role-Based Access Control) and Finance modules.

## Design Principles

- **ERP-Ready**: Modular design to easily extend into full ERP (HR, Accounting, CRM, etc.)
- **Clean Architecture**: Database layer separated from business logic
- **Multi-tenant Ready**: Outlet-based data isolation
- **Audit Trail**: Complete tracking of all changes
- **Soft Delete**: Data recovery capability

## Module Overview

| Module | Tables | Description |
|--------|--------|-------------|
| **RBAC** | roles, permissions, role_permissions, users, user_roles, user_sessions, user_outlets | Access control & authentication (multi-role support) |
| **Organization** | outlets, outlet_settings | Multi-store management |
| **Product** | categories, products, product_variants, product_images | Product catalog |
| **Warehouse** | warehouses, warehouse_locations, warehouse_stocks | Storage & location management |
| **Inventory** | inventories, stock_movements, stock_transfers | Stock management & transfers |
| **Sales** | sales_orders, sales_order_items, sales_order_discounts, payments | POS transactions |
| **Purchase** | suppliers, purchase_orders, purchase_order_items, goods_receipts, goods_receipt_items | Procurement & receiving |
| **Customer** | customers, customer_addresses, loyalty_transactions | CRM & loyalty |
| **Finance** | financial_transactions, chart_of_accounts, journal_entries, journal_lines, cash_registers, cash_sessions, cash_movements, expenses, expense_categories, payment_methods, tax_configs | Accounting, transaction ledger & cash management |
| **Promotion** | promotions, promotion_rules, promotion_products | Discount & promo |
| **Event** | domain_events, event_outbox, event_subscriptions | Event-driven architecture |
| **Audit** | audit_logs | System audit trail |

## Entity Relationship Diagram

### Visual ERD

```
┌──────────────────────────────────────────────────────────────────────────────────────────────────────────────────┐
│                                    POS SYSTEM - ENTITY RELATIONSHIP DIAGRAM                                      │
│                                         (ERP-Ready with RBAC & Finance)                                          │
└──────────────────────────────────────────────────────────────────────────────────────────────────────────────────┘

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  RBAC MODULE (Role-Based Access Control) - MULTI-ROLE SUPPORT                                                   ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────┐       ┌──────────────────┐       ┌─────────────┐       ┌─────────────┐                         ║
║  │ PERMISSIONS │       │ ROLE_PERMISSIONS │       │    ROLES    │       │ USER_ROLES  │                         ║
║  ├─────────────┤       ├──────────────────┤       ├─────────────┤       ├─────────────┤                         ║
║  │ PK id       │◄──────│ FK permission_id │       │ PK id       │◄──────│ FK role_id  │                         ║
║  │    module   │       │ FK role_id       │──────▶│    name     │       │ FK user_id  │──┐                      ║
║  │    resource │       │    granted_at    │       │    desc     │       │  is_primary │  │                      ║
║  │    action   │       └──────────────────┘       │    level    │       │  outlet_id  │  │ (User can have       ║
║  │    desc     │                                  └─────────────┘       └─────────────┘  │  different roles     ║
║  └─────────────┘                                                               │         │  per outlet)         ║
║                                                                                │         │                      ║
║                                                                                ▼         │                      ║
║  ┌─────────────┐       ┌──────────────────┐       ┌─────────────┐◄────────────┘         │                      ║
║  │   OUTLETS   │       │  USER_SESSIONS   │       │    USERS    │                       │                      ║
║  ├─────────────┤       ├──────────────────┤       ├─────────────┤                       │                      ║
║  │ PK id       │◄──────│ FK user_id       │◄──────│ PK id       │◄──────────────────────┘                      ║
║  │    name     │       │    token         │       │    email    │                                               ║
║  │    code     │       │    ip_address    │       │    name     │       ┌─────────────┐                         ║
║  │    address  │       │    user_agent    │       │    status   │       │USER_OUTLETS │                         ║
║  │    settings │       │    expires_at    │       └──────┬──────┘       ├─────────────┤                         ║
║  └─────────────┘       └──────────────────┘              │              │ FK user_id  │                         ║
║                                                          └─────────────▶│ FK outlet_id│                         ║
║                                                                         │  is_primary │                         ║
║  MULTI-ROLE EXAMPLE:                                                    └─────────────┘                         ║
║  ┌────────────────────────────────────────────────────────────────────────────────────────┐                     ║
║  │ User: John (id=1)                                                                      │                     ║
║  │   ├── Outlet A (id=1): Manager + Accountant                                            │                     ║
║  │   └── Outlet B (id=2): Cashier only                                                    │                     ║
║  │                                                                                        │                     ║
║  │ user_roles: [(user=1, role=manager, outlet=1), (user=1, role=accountant, outlet=1),   │                     ║
║  │              (user=1, role=cashier, outlet=2)]                                         │                     ║
║  └────────────────────────────────────────────────────────────────────────────────────────┘                     ║
║                                                                                                                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  PRODUCT & INVENTORY MODULE                                                                                      ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │ CATEGORIES  │       │  PRODUCTS   │       │  VARIANTS   │       │   IMAGES    │                              ║
║  ├─────────────┤       ├─────────────┤       ├─────────────┤       ├─────────────┤                              ║
║  │ PK id       │◄──────│ FK cat_id   │──────▶│ FK prod_id  │       │ FK prod_id  │                              ║
║  │ FK parent   │──┐    │ PK id       │       │ PK id       │       │ PK id       │                              ║
║  │    name     │◄─┘    │    sku      │       │    sku      │       │    url      │                              ║
║  │    sort     │       │    name     │       │    name     │       │    primary  │                              ║
║  └─────────────┘       │    price    │       │    price_adj│       └─────────────┘                              ║
║                        └──────┬──────┘       └─────────────┘                                                    ║
║                               │                                                                                  ║
║                               │ 1:N                                                                              ║
║                               ▼                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                                                    ║
║  │   OUTLETS   │──────▶│ INVENTORIES │       │STOCK_MOVEMT │                                                    ║
║  └─────────────┘  1:N  ├─────────────┤       ├─────────────┤                                                    ║
║                        │ FK outlet_id│       │ FK outlet_id│                                                    ║
║                        │ FK prod_id  │◄──────│ FK prod_id  │                                                    ║
║                        │    qty      │  1:N  │    type     │                                                    ║
║                        │    reserved │       │    qty      │                                                    ║
║                        └─────────────┘       │    ref_type │                                                    ║
║                                              └─────────────┘                                                    ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  WAREHOUSE MODULE                                                                                                ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │ WAREHOUSES  │──────▶│WH_LOCATIONS │──────▶│ WH_STOCKS   │       │STK_TRANSFERS│                              ║
║  ├─────────────┤  1:N  ├─────────────┤  1:N  ├─────────────┤       ├─────────────┤                              ║
║  │ PK id       │       │ PK id       │       │ PK id       │       │ PK id       │                              ║
║  │ FK outlet   │       │ FK wh_id    │       │ FK loc_id   │       │ FK from_wh  │                              ║
║  │    code     │       │    code     │       │ FK prod_id  │       │ FK to_wh    │                              ║
║  │    name     │       │    name     │       │    qty      │       │    status   │                              ║
║  │    type     │       │    zone     │       │    min_qty  │       │    items    │                              ║
║  │    address  │       │    is_active│       │    max_qty  │       └─────────────┘                              ║
║  └─────────────┘       └─────────────┘       └─────────────┘                                                    ║
║                                                                                                                  ║
║  Warehouse Types: CENTRAL (main distribution), OUTLET (store storage), TRANSIT (in-transfer)                    ║
║  Location Zones: RECEIVING, STORAGE, PICKING, PACKING, SHIPPING, DAMAGED                                        ║
║                                                                                                                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  SALES & CUSTOMER MODULE                                                                                         ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │  CUSTOMERS  │       │CUST_ADDRESS │       │LOYALTY_TXN  │       │ PROMOTIONS  │                              ║
║  ├─────────────┤       ├─────────────┤       ├─────────────┤       ├─────────────┤                              ║
║  │ PK id       │──────▶│ FK cust_id  │       │ FK cust_id  │◄──────│ PK id       │                              ║
║  │    name     │  1:N  │ PK id       │       │ PK id       │       │    code     │                              ║
║  │    phone    │       │    address  │       │    points   │       │    type     │                              ║
║  │    email    │       │    is_main  │       │    type     │       │    value    │                              ║
║  │    points   │       └─────────────┘       │ FK order_id │       │    rules    │                              ║
║  │    tier     │                             └─────────────┘       └─────────────┘                              ║
║  └──────┬──────┘                                                                                                 ║
║         │                                                                                                        ║
║         │ 1:N                                                                                                    ║
║         ▼                                                                                                        ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │SALES_ORDERS │──────▶│ SALES_ITEMS │       │SALES_DISCNT │       │  PAYMENTS   │                              ║
║  ├─────────────┤  1:N  ├─────────────┤       ├─────────────┤       ├─────────────┤                              ║
║  │ PK id       │       │ FK order_id │       │ FK order_id │◄──────│ FK order_id │                              ║
║  │ FK outlet   │       │ FK prod_id  │       │ FK promo_id │  1:N  │ PK id       │                              ║
║  │ FK user     │       │    qty      │       │    amount   │       │    method   │                              ║
║  │ FK customer │       │    price    │       └─────────────┘       │    amount   │                              ║
║  │    order_no │       │    total    │                             │    status   │                              ║
║  │    total    │       └─────────────┘                             └─────────────┘                              ║
║  └─────────────┘                                                                                                 ║
║                                                                                                                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  PURCHASE MODULE (with Goods Receipt)                                                                            ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                                                    ║
║  │  SUPPLIERS  │──────▶│PURCHASE_ORD │──────▶│  PO_ITEMS   │                                                    ║
║  ├─────────────┤  1:N  ├─────────────┤  1:N  ├─────────────┤                                                    ║
║  │ PK id       │       │ PK id       │       │ PK id       │                                                    ║
║  │    name     │       │ FK supplier │       │ FK po_id    │                                                    ║
║  │    phone    │       │ FK outlet   │       │ FK prod_id  │                                                    ║
║  │    email    │       │    po_no    │       │    qty      │                                                    ║
║  │    terms    │       │    status   │       │    cost     │                                                    ║
║  └─────────────┘       │    total    │       │    received │                                                    ║
║                        └─────────────┘       └─────────────┘                                                    ║
║                                                                                                                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  FINANCE MODULE (Accounting, Cash Management & Transaction Ledger)                                               ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────────────────────────────────────────────────────────────────────────────────────────────────┐    ║
║  │  TRANSACTION LEDGER (Single source of truth for all money IN/OUT)                                       │    ║
║  └─────────────────────────────────────────────────────────────────────────────────────────────────────────┘    ║
║                                                                                                                  ║
║  ┌───────────────────────────────────────────────────────────────────────────────────────────────────────┐      ║
║  │                              FINANCIAL_TRANSACTIONS (Transaction Ledger)                               │      ║
║  ├───────────────────────────────────────────────────────────────────────────────────────────────────────┤      ║
║  │ PK id            │ FK outlet_id      │ FK user_id        │ transaction_no   │ transaction_date       │      ║
║  │ transaction_type │ direction (IN/OUT)│ amount            │ balance_before   │ balance_after          │      ║
║  │ payment_method   │ reference_type    │ reference_id      │ counterparty     │ description            │      ║
║  │ status           │ reconciled        │ reconciled_at     │ created_at       │                        │      ║
║  └───────────────────────────────────────────────────────────────────────────────────────────────────────┘      ║
║         ▲                    ▲                    ▲                    ▲                    ▲                   ║
║         │                    │                    │                    │                    │                   ║
║    ┌────┴────┐          ┌────┴────┐          ┌────┴────┐          ┌────┴────┐          ┌────┴────┐              ║
║    │  SALE   │          │PURCHASE │          │ EXPENSE │          │ REFUND  │          │CASH I/O │              ║
║    │   IN    │          │   OUT   │          │   OUT   │          │   OUT   │          │  IN/OUT │              ║
║    └─────────┘          └─────────┘          └─────────┘          └─────────┘          └─────────┘              ║
║                                                                                                                  ║
║  ┌─────────────────────────────────────────────────────────────────────────────────────────────────────────┐    ║
║  │  CHART OF ACCOUNTS (COA)                                                                                │    ║
║  └─────────────────────────────────────────────────────────────────────────────────────────────────────────┘    ║
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                                                    ║
║  │CHART_OF_ACC │──────▶│JOURNAL_ENTRY│──────▶│JOURNAL_LINE │                                                    ║
║  ├─────────────┤  1:N  ├─────────────┤  1:N  ├─────────────┤                                                    ║
║  │ PK id       │       │ PK id       │       │ PK id       │                                                    ║
║  │    code     │       │    entry_no │       │ FK entry_id │                                                    ║
║  │    name     │       │    date     │       │ FK account  │                                                    ║
║  │    type     │       │    ref_type │       │    debit    │                                                    ║
║  │    parent   │       │    ref_id   │       │    credit   │                                                    ║
║  │    balance  │       │    status   │       │    desc     │                                                    ║
║  └─────────────┘       └─────────────┘       └─────────────┘                                                    ║
║                                                                                                                  ║
║  ┌─────────────────────────────────────────────────────────────────────────────────────────────────────────┐    ║
║  │  CASH MANAGEMENT                                                                                        │    ║
║  └─────────────────────────────────────────────────────────────────────────────────────────────────────────┘    ║
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │CASH_REGISTER│──────▶│CASH_SESSION │──────▶│CASH_MOVEMNT │       │  EXPENSES   │                              ║
║  ├─────────────┤  1:N  ├─────────────┤  1:N  ├─────────────┤       ├─────────────┤                              ║
║  │ PK id       │       │ PK id       │       │ PK id       │       │ PK id       │                              ║
║  │ FK outlet   │       │ FK register │       │ FK session  │       │ FK outlet   │                              ║
║  │    name     │       │ FK user     │       │    type     │       │ FK category │                              ║
║  │    status   │       │    open_amt │       │    amount   │       │ FK user     │                              ║
║  └─────────────┘       │    close_amt│       │    ref      │       │    amount   │                              ║
║                        │    status   │       └─────────────┘       │    status   │                              ║
║                        └─────────────┘                             └─────────────┘                              ║
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │EXPENSE_CATEG│──────▶│  EXPENSES   │       │ TAX_CONFIGS │       │PAYMENT_MTHD │                              ║
║  ├─────────────┤  1:N  └─────────────┘       ├─────────────┤       ├─────────────┤                              ║
║  │ PK id       │                             │ PK id       │       │ PK id       │                              ║
║  │    name     │                             │    name     │       │    name     │                              ║
║  │ FK coa_id   │ (maps to COA)               │    rate     │       │    type     │                              ║
║  └─────────────┘                             │    type     │       │    is_active│                              ║
║                                              └─────────────┘       └─────────────┘                              ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  EVENT-DRIVEN MODULE (Real-time Data & Event Sourcing)                                                           ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────────────────────────────────────────────────────────────────────────────────────────────────┐    ║
║  │  TRANSACTIONAL OUTBOX PATTERN (Guaranteed Event Delivery)                                               │    ║
║  └─────────────────────────────────────────────────────────────────────────────────────────────────────────┘    ║
║                                                                                                                  ║
║  ┌─────────────┐       ┌─────────────┐       ┌─────────────┐       ┌─────────────┐                              ║
║  │DOMAIN_EVENTS│       │EVENT_OUTBOX │       │EVENT_SUBSCR │       │  WEBSOCKET  │                              ║
║  ├─────────────┤       ├─────────────┤       ├─────────────┤       │  (Runtime)  │                              ║
║  │ PK id       │──────▶│ PK id       │──────▶│ PK id       │       ├─────────────┤                              ║
║  │    type     │       │ FK event_id │       │    event    │       │ Connected   │                              ║
║  │    agg_type │       │    status   │       │    handler  │       │ clients for │                              ║
║  │    agg_id   │       │    retries  │       │    endpoint │       │ real-time   │                              ║
║  │    payload  │       │    sent_at  │       │    active   │       │ updates     │                              ║
║  │    metadata │       │    error    │       └─────────────┘       └─────────────┘                              ║
║  │    occurred │       └─────────────┘                                                                          ║
║  └─────────────┘                                                                                                 ║
║                                                                                                                  ║
║  EVENT FLOW:                                                                                                     ║
║  ┌────────────────────────────────────────────────────────────────────────────────────────────────────────┐     ║
║  │                                                                                                        │     ║
║  │  1. Business Action     2. Store Event      3. Publish         4. Consume           5. Real-time      │     ║
║  │  ┌──────────────┐      ┌──────────────┐    ┌──────────────┐   ┌──────────────┐    ┌──────────────┐    │     ║
║  │  │ CreateOrder  │─────▶│domain_events │───▶│ event_outbox │──▶│  RabbitMQ/   │───▶│  WebSocket   │    │     ║
║  │  │ UseCase      │      │ (same TX)    │    │ (worker)     │   │  NATS        │    │  to Frontend │    │     ║
║  │  └──────────────┘      └──────────────┘    └──────────────┘   └──────────────┘    └──────────────┘    │     ║
║  │                                                   │                  │                                 │     ║
║  │                                                   │                  ▼                                 │     ║
║  │                                                   │           ┌──────────────┐                         │     ║
║  │                                                   └──────────▶│ Update Stock │ (Inventory Service)    │     ║
║  │                                                               │ Update Stats │ (Report Service)       │     ║
║  │                                                               │ Send Notif   │ (Notification Service) │     ║
║  │                                                               └──────────────┘                         │     ║
║  └────────────────────────────────────────────────────────────────────────────────────────────────────────┘     ║
║                                                                                                                  ║
║  EVENT TYPES:                                                                                                    ║
║  • order.created, order.completed, order.voided, order.refunded                                                 ║
║  • inventory.updated, inventory.low_stock, inventory.transfer_completed                                         ║
║  • payment.received, payment.refunded                                                                           ║
║  • customer.registered, customer.points_earned                                                                  ║
║  • cash_session.opened, cash_session.closed                                                                     ║
║  • expense.submitted, expense.approved                                                                          ║
║                                                                                                                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

╔══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╗
║  AUDIT MODULE                                                                                                    ║
╠══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╣
║                                                                                                                  ║
║  ┌─────────────┐                                                                                                ║
║  │ AUDIT_LOGS  │       All tables have: created_at, updated_at, deleted_at (soft delete)                       ║
║  ├─────────────┤       All changes tracked with user_id, action, old/new values                                 ║
║  │ PK id       │                                                                                                ║
║  │ FK user_id  │                                                                                                ║
║  │    action   │                                                                                                ║
║  │    entity   │                                                                                                ║
║  │    old_val  │                                                                                                ║
║  │    new_val  │                                                                                                ║
║  │    ip       │                                                                                                ║
║  └─────────────┘                                                                                                ║
║                                                                                                                  ║
╚══════════════════════════════════════════════════════════════════════════════════════════════════════════════════╝

LEGEND:
═══════
  PK = Primary Key          1:N = One-to-Many Relationship
  FK = Foreign Key          ──▶ = References / Links to
  ╔═╗ = Module boundary
```

### Mermaid ERD

```mermaid
erDiagram
    %% ==========================================
    %% RBAC MODULE (Multi-Role Support)
    %% ==========================================
    permissions ||--o{ role_permissions : granted_to
    roles ||--o{ role_permissions : has
    roles ||--o{ user_roles : assigned_to
    users ||--o{ user_roles : has_roles
    outlets ||--o{ user_roles : scoped_to
    users ||--o{ user_sessions : has
    users ||--o{ user_outlets : works_at
    outlets ||--o{ user_outlets : employs

    %% ==========================================
    %% ORGANIZATION MODULE
    %% ==========================================
    outlets ||--o{ outlet_settings : has

    %% ==========================================
    %% PRODUCT MODULE
    %% ==========================================
    categories ||--o{ categories : parent_of
    categories ||--o{ products : contains
    products ||--o{ product_variants : has
    products ||--o{ product_images : has

    %% ==========================================
    %% WAREHOUSE MODULE
    %% ==========================================
    outlets ||--o{ warehouses : has
    warehouses ||--o{ warehouse_locations : contains
    warehouse_locations ||--o{ warehouse_stocks : stores
    products ||--o{ warehouse_stocks : stored_in
    product_variants ||--o{ warehouse_stocks : stored_in
    
    warehouses ||--o{ stock_transfers : from
    warehouses ||--o{ stock_transfers : to
    users ||--o{ stock_transfers : created_by
    stock_transfers ||--|{ stock_transfer_items : contains
    products ||--o{ stock_transfer_items : transferred

    %% ==========================================
    %% INVENTORY MODULE
    %% ==========================================
    outlets ||--o{ inventories : stores
    warehouses ||--o{ inventories : in_warehouse
    products ||--o{ inventories : tracked_in
    products ||--o{ stock_movements : affects
    outlets ||--o{ stock_movements : occurs_at
    warehouses ||--o{ stock_movements : at_warehouse
    users ||--o{ stock_movements : created_by

    %% ==========================================
    %% CUSTOMER MODULE
    %% ==========================================
    customers ||--o{ customer_addresses : has
    customers ||--o{ loyalty_transactions : earns

    %% ==========================================
    %% SALES MODULE
    %% ==========================================
    customers ||--o{ sales_orders : places
    users ||--o{ sales_orders : creates
    outlets ||--o{ sales_orders : happens_at
    sales_orders ||--|{ sales_order_items : contains
    products ||--o{ sales_order_items : sold_as
    product_variants ||--o{ sales_order_items : variant_of
    sales_orders ||--o{ payments : paid_by
    sales_orders ||--o{ sales_order_discounts : has
    promotions ||--o{ sales_order_discounts : applied_from
    sales_orders ||--o{ loyalty_transactions : generates

    %% ==========================================
    %% PURCHASE MODULE (with Goods Receipt)
    %% ==========================================
    suppliers ||--o{ purchase_orders : receives
    users ||--o{ purchase_orders : creates
    outlets ||--o{ purchase_orders : for
    warehouses ||--o{ purchase_orders : deliver_to
    purchase_orders ||--|{ purchase_order_items : contains
    products ||--o{ purchase_order_items : procured_as
    
    purchase_orders ||--o{ goods_receipts : received_as
    warehouses ||--o{ goods_receipts : received_at
    users ||--o{ goods_receipts : received_by
    goods_receipts ||--|{ goods_receipt_items : contains

    %% ==========================================
    %% PROMOTION MODULE
    %% ==========================================
    promotions ||--o{ promotion_rules : has
    promotions ||--o{ promotion_products : applies_to
    products ||--o{ promotion_products : included_in

    %% ==========================================
    %% EVENT-DRIVEN MODULE
    %% ==========================================
    domain_events ||--o{ event_outbox : queued_in
    event_subscriptions ||--o{ domain_events : listens_to

    %% ==========================================
    %% FINANCE MODULE
    %% ==========================================
    
    %% Transaction Ledger (Central money tracking)
    outlets ||--o{ financial_transactions : has
    users ||--o{ financial_transactions : created_by
    payment_methods ||--o{ financial_transactions : paid_via
    sales_orders ||--o{ financial_transactions : generates_in
    purchase_orders ||--o{ financial_transactions : generates_out
    expenses ||--o{ financial_transactions : generates_out
    cash_sessions ||--o{ financial_transactions : records
    
    %% Chart of Accounts & Journal
    chart_of_accounts ||--o{ chart_of_accounts : parent_of
    chart_of_accounts ||--o{ journal_lines : posted_to
    journal_entries ||--|{ journal_lines : contains
    financial_transactions ||--o{ journal_entries : creates
    
    %% Cash Management
    outlets ||--o{ cash_registers : has
    cash_registers ||--o{ cash_sessions : opens
    users ||--o{ cash_sessions : operates
    cash_sessions ||--o{ cash_movements : records
    cash_sessions ||--o{ sales_orders : processes
    
    %% Expenses
    expense_categories ||--o{ expenses : categorizes
    chart_of_accounts ||--o{ expense_categories : maps_to
    outlets ||--o{ expenses : incurs
    users ||--o{ expenses : submits

    %% Tax & Payment Methods
    tax_configs ||--o{ sales_order_items : applies_to
    tax_configs ||--o{ purchase_order_items : applies_to
    outlets ||--o{ payment_methods : accepts

    %% ==========================================
    %% AUDIT MODULE
    %% ==========================================
    users ||--o{ audit_logs : performs

    %% ===== RBAC ENTITIES =====

    permissions {
        bigint id PK
        varchar(50) module
        varchar(50) resource
        varchar(30) action
        varchar(200) description
        timestamp created_at
    }

    roles {
        bigint id PK
        varchar(50) name UK
        varchar(200) description
        int level
        boolean is_system
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    role_permissions {
        bigint id PK
        bigint role_id FK
        bigint permission_id FK
        timestamp granted_at
        bigint granted_by FK
    }

    users {
        bigint id PK
        varchar(100) full_name
        varchar(100) email UK
        varchar(20) phone
        varchar(255) password_hash
        varchar(20) status
        boolean is_email_verified
        varchar(100) avatar_url
        timestamp last_login_at
        timestamp password_changed_at
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    user_roles {
        bigint id PK
        bigint user_id FK
        bigint role_id FK
        bigint outlet_id FK
        boolean is_primary
        timestamp assigned_at
        timestamp expires_at
        bigint assigned_by FK
    }

    user_sessions {
        bigint id PK
        bigint user_id FK
        bigint outlet_id FK
        varchar(500) access_token
        varchar(500) refresh_token
        varchar(45) ip_address
        varchar(500) user_agent
        timestamp expires_at
        timestamp created_at
        timestamp revoked_at
    }

    user_outlets {
        bigint id PK
        bigint user_id FK
        bigint outlet_id FK
        boolean is_primary
        timestamp assigned_at
    }

    %% ===== ORGANIZATION ENTITIES =====

    outlets {
        bigint id PK
        varchar(20) code UK
        varchar(100) name
        text address
        varchar(20) phone
        varchar(100) email
        varchar(50) timezone
        varchar(3) currency
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    outlet_settings {
        bigint id PK
        bigint outlet_id FK
        varchar(50) key
        text value
        varchar(20) type
        timestamp updated_at
    }

    %% ===== PRODUCT ENTITIES =====

    categories {
        bigint id PK
        bigint parent_id FK
        varchar(100) name
        varchar(100) slug UK
        text description
        varchar(255) image_url
        int sort_order
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    products {
        bigint id PK
        bigint category_id FK
        varchar(50) sku UK
        varchar(100) barcode UK
        varchar(200) name
        text description
        decimal(15_2) base_price
        decimal(15_2) cost_price
        varchar(20) unit
        boolean track_inventory
        boolean is_active
        jsonb attributes
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    product_variants {
        bigint id PK
        bigint product_id FK
        varchar(50) sku UK
        varchar(100) variant_name
        decimal(15_2) price_adjustment
        decimal(15_2) cost_adjustment
        jsonb attributes
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    product_images {
        bigint id PK
        bigint product_id FK
        varchar(500) image_url
        int sort_order
        boolean is_primary
        timestamp created_at
    }

    %% ===== WAREHOUSE ENTITIES =====

    warehouses {
        bigint id PK
        bigint outlet_id FK
        varchar(20) code UK
        varchar(100) name
        varchar(30) type
        text address
        varchar(20) phone
        varchar(100) contact_person
        boolean is_default
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    warehouse_locations {
        bigint id PK
        bigint warehouse_id FK
        varchar(50) code UK
        varchar(100) name
        varchar(30) zone
        varchar(20) aisle
        varchar(20) rack
        varchar(20) shelf
        varchar(20) bin
        int capacity
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    warehouse_stocks {
        bigint id PK
        bigint location_id FK
        bigint product_id FK
        bigint variant_id FK
        decimal(15_4) qty_on_hand
        decimal(15_4) qty_reserved
        decimal(15_4) qty_available
        decimal(15_4) min_qty
        decimal(15_4) max_qty
        varchar(50) batch_no
        date expiry_date
        timestamp last_count_at
        timestamp updated_at
    }

    stock_transfers {
        bigint id PK
        varchar(50) transfer_no UK
        bigint from_warehouse_id FK
        bigint to_warehouse_id FK
        bigint created_by FK
        bigint approved_by FK
        varchar(20) status
        varchar(200) reason
        date transfer_date
        date received_date
        timestamp created_at
        timestamp updated_at
    }

    stock_transfer_items {
        bigint id PK
        bigint transfer_id FK
        bigint product_id FK
        bigint variant_id FK
        decimal(15_4) qty_requested
        decimal(15_4) qty_sent
        decimal(15_4) qty_received
        text notes
        timestamp created_at
    }

    %% ===== INVENTORY ENTITIES =====

    inventories {
        bigint id PK
        bigint outlet_id FK
        bigint warehouse_id FK
        bigint product_id FK
        bigint variant_id FK
        decimal(15_4) qty_on_hand
        decimal(15_4) qty_reserved
        decimal(15_4) qty_available
        decimal(15_4) reorder_level
        decimal(15_4) reorder_qty
        timestamp last_count_at
        timestamp updated_at
    }

    stock_movements {
        bigint id PK
        bigint outlet_id FK
        bigint product_id FK
        bigint variant_id FK
        varchar(30) movement_type
        decimal(15_4) qty
        decimal(15_4) qty_before
        decimal(15_4) qty_after
        decimal(15_2) unit_cost
        varchar(50) reference_type
        bigint reference_id
        text notes
        bigint created_by FK
        timestamp created_at
    }

    %% ===== CUSTOMER ENTITIES =====

    customers {
        bigint id PK
        varchar(50) code UK
        varchar(100) name
        varchar(20) phone UK
        varchar(100) email
        date birth_date
        varchar(10) gender
        int loyalty_points
        varchar(20) membership_tier
        decimal(15_2) total_spent
        int total_orders
        timestamp joined_at
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    customer_addresses {
        bigint id PK
        bigint customer_id FK
        varchar(50) label
        text address
        varchar(100) city
        varchar(100) province
        varchar(10) postal_code
        varchar(50) country
        boolean is_default
        timestamp created_at
    }

    loyalty_transactions {
        bigint id PK
        bigint customer_id FK
        bigint sales_order_id FK
        varchar(20) type
        int points
        int points_balance
        varchar(200) description
        timestamp expires_at
        timestamp created_at
    }

    %% ===== SALES ENTITIES =====

    sales_orders {
        bigint id PK
        bigint outlet_id FK
        bigint user_id FK
        bigint customer_id FK
        bigint cash_session_id FK
        varchar(50) order_no UK
        varchar(20) order_type
        varchar(20) status
        timestamp order_time
        decimal(15_2) subtotal
        decimal(15_2) discount_total
        decimal(15_2) tax_total
        decimal(15_2) service_charge
        decimal(15_2) rounding
        decimal(15_2) grand_total
        decimal(15_2) amount_paid
        decimal(15_2) change_amount
        text notes
        jsonb metadata
        timestamp created_at
        timestamp updated_at
    }

    sales_order_items {
        bigint id PK
        bigint sales_order_id FK
        bigint product_id FK
        bigint variant_id FK
        bigint tax_config_id FK
        varchar(200) product_name
        varchar(50) product_sku
        decimal(15_4) qty
        decimal(15_2) unit_price
        decimal(15_2) cost_price
        decimal(15_2) discount_amount
        decimal(15_2) tax_amount
        decimal(15_2) line_total
        text notes
        timestamp created_at
    }

    sales_order_discounts {
        bigint id PK
        bigint sales_order_id FK
        bigint promotion_id FK
        varchar(100) discount_name
        varchar(20) discount_type
        decimal(15_2) discount_value
        decimal(15_2) discount_amount
        timestamp created_at
    }

    payments {
        bigint id PK
        bigint sales_order_id FK
        varchar(30) payment_method
        decimal(15_2) amount
        decimal(15_2) fee_amount
        varchar(50) reference_no
        varchar(20) status
        jsonb gateway_response
        timestamp paid_at
        timestamp created_at
        timestamp updated_at
    }

    %% ===== PURCHASE ENTITIES =====

    suppliers {
        bigint id PK
        varchar(50) code UK
        varchar(100) name
        varchar(20) phone
        varchar(100) email
        text address
        varchar(100) contact_person
        varchar(50) payment_terms
        int payment_days
        decimal(15_2) credit_limit
        boolean is_active
        timestamp created_at
        timestamp updated_at
        timestamp deleted_at
    }

    purchase_orders {
        bigint id PK
        bigint supplier_id FK
        bigint outlet_id FK
        bigint user_id FK
        varchar(50) po_no UK
        varchar(20) status
        date order_date
        date expected_date
        decimal(15_2) subtotal
        decimal(15_2) tax_total
        decimal(15_2) discount_total
        decimal(15_2) shipping_cost
        decimal(15_2) total_amount
        text notes
        timestamp received_at
        bigint received_by FK
        timestamp created_at
        timestamp updated_at
    }

    purchase_order_items {
        bigint id PK
        bigint purchase_order_id FK
        bigint product_id FK
        bigint variant_id FK
        bigint tax_config_id FK
        decimal(15_4) qty_ordered
        decimal(15_4) qty_received
        decimal(15_2) unit_cost
        decimal(15_2) tax_amount
        decimal(15_2) discount_amount
        decimal(15_2) line_total
        timestamp created_at
    }

    goods_receipts {
        bigint id PK
        bigint purchase_order_id FK
        bigint warehouse_id FK
        bigint received_by FK
        varchar(50) receipt_no UK
        date receipt_date
        varchar(20) status
        text notes
        timestamp created_at
        timestamp updated_at
    }

    goods_receipt_items {
        bigint id PK
        bigint goods_receipt_id FK
        bigint po_item_id FK
        bigint product_id FK
        bigint variant_id FK
        bigint location_id FK
        decimal(15_4) qty_received
        decimal(15_4) qty_rejected
        varchar(200) reject_reason
        varchar(50) batch_no
        date expiry_date
        timestamp created_at
    }

    %% ===== PROMOTION ENTITIES =====

    promotions {
        bigint id PK
        varchar(100) name
        varchar(50) code UK
        varchar(30) type
        decimal(15_2) value
        decimal(15_2) min_purchase
        decimal(15_2) max_discount
        int usage_limit
        int usage_count
        int per_customer_limit
        date start_date
        date end_date
        boolean is_active
        boolean is_combinable
        jsonb conditions
        timestamp created_at
        timestamp updated_at
    }

    promotion_rules {
        bigint id PK
        bigint promotion_id FK
        varchar(50) rule_type
        varchar(50) operator
        text value
        int priority
        timestamp created_at
    }

    promotion_products {
        bigint id PK
        bigint promotion_id FK
        bigint product_id FK
        bigint category_id FK
        timestamp created_at
    }

    %% ===== EVENT-DRIVEN ENTITIES =====

    domain_events {
        bigint id PK
        uuid event_id UK
        varchar(100) event_type
        varchar(100) aggregate_type
        bigint aggregate_id
        int version
        jsonb payload
        jsonb metadata
        timestamp occurred_at
        timestamp created_at
    }

    event_outbox {
        bigint id PK
        bigint event_id FK
        varchar(100) event_type
        varchar(50) destination
        varchar(20) status
        int retry_count
        timestamp scheduled_at
        timestamp sent_at
        text error_message
        timestamp created_at
    }

    event_subscriptions {
        bigint id PK
        varchar(100) event_type
        varchar(100) handler_name
        varchar(255) endpoint
        varchar(20) protocol
        boolean is_active
        jsonb config
        timestamp created_at
        timestamp updated_at
    }

    %% ===== FINANCE ENTITIES =====

    financial_transactions {
        bigint id PK
        bigint outlet_id FK
        bigint user_id FK
        bigint cash_session_id FK
        bigint payment_method_id FK
        varchar(50) transaction_no UK
        timestamp transaction_date
        varchar(30) transaction_type
        varchar(10) direction
        decimal(15_2) amount
        decimal(15_2) fee_amount
        decimal(15_2) net_amount
        decimal(15_2) balance_before
        decimal(15_2) balance_after
        varchar(50) reference_type
        bigint reference_id
        varchar(100) counterparty_name
        varchar(200) description
        varchar(20) status
        boolean is_reconciled
        timestamp reconciled_at
        bigint reconciled_by FK
        jsonb metadata
        timestamp created_at
        timestamp updated_at
    }

    payment_methods {
        bigint id PK
        bigint outlet_id FK
        varchar(50) code UK
        varchar(100) name
        varchar(30) type
        decimal(5_2) fee_percentage
        decimal(15_2) fee_fixed
        boolean is_active
        int sort_order
        jsonb settings
        timestamp created_at
        timestamp updated_at
    }

    chart_of_accounts {
        bigint id PK
        bigint parent_id FK
        varchar(20) code UK
        varchar(100) name
        varchar(30) account_type
        varchar(20) normal_balance
        text description
        boolean is_active
        boolean is_system
        int level
        timestamp created_at
        timestamp updated_at
    }

    journal_entries {
        bigint id PK
        varchar(50) entry_no UK
        date entry_date
        varchar(50) reference_type
        bigint reference_id
        varchar(200) description
        decimal(15_2) total_debit
        decimal(15_2) total_credit
        varchar(20) status
        bigint created_by FK
        bigint approved_by FK
        timestamp approved_at
        timestamp created_at
        timestamp updated_at
    }

    journal_lines {
        bigint id PK
        bigint journal_entry_id FK
        bigint account_id FK
        varchar(200) description
        decimal(15_2) debit_amount
        decimal(15_2) credit_amount
        bigint outlet_id FK
        timestamp created_at
    }

    cash_registers {
        bigint id PK
        bigint outlet_id FK
        varchar(50) name
        varchar(50) code UK
        varchar(20) status
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    cash_sessions {
        bigint id PK
        bigint cash_register_id FK
        bigint user_id FK
        varchar(50) session_no UK
        decimal(15_2) opening_amount
        decimal(15_2) closing_amount
        decimal(15_2) expected_amount
        decimal(15_2) difference
        varchar(20) status
        timestamp opened_at
        timestamp closed_at
        text closing_notes
        bigint closed_by FK
    }

    cash_movements {
        bigint id PK
        bigint cash_session_id FK
        varchar(30) movement_type
        decimal(15_2) amount
        varchar(200) description
        varchar(50) reference_type
        bigint reference_id
        bigint created_by FK
        timestamp created_at
    }

    expense_categories {
        bigint id PK
        bigint coa_id FK
        varchar(100) name
        varchar(100) code UK
        text description
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    expenses {
        bigint id PK
        bigint outlet_id FK
        bigint category_id FK
        bigint user_id FK
        varchar(50) expense_no UK
        date expense_date
        decimal(15_2) amount
        decimal(15_2) tax_amount
        varchar(200) description
        varchar(255) receipt_url
        varchar(20) status
        bigint approved_by FK
        timestamp approved_at
        timestamp created_at
        timestamp updated_at
    }

    tax_configs {
        bigint id PK
        varchar(50) name
        varchar(20) code UK
        decimal(5_2) rate
        varchar(20) type
        boolean is_inclusive
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    %% ===== AUDIT ENTITY =====

    audit_logs {
        bigint id PK
        bigint user_id FK
        varchar(50) action
        varchar(50) entity_type
        bigint entity_id
        jsonb old_values
        jsonb new_values
        varchar(45) ip_address
        varchar(500) user_agent
        timestamp created_at
    }
```

## Table Definitions

---

### RBAC Module (Role-Based Access Control)

#### 1. permissions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | Auto-increment ID |
| module | VARCHAR(50) | NOT NULL | Module name (pos, inventory, finance, etc.) |
| resource | VARCHAR(50) | NOT NULL | Resource name (products, orders, etc.) |
| action | VARCHAR(30) | NOT NULL | Action (create, read, update, delete, export, etc.) |
| description | VARCHAR(200) | | Human-readable description |
| created_at | TIMESTAMP | DEFAULT NOW() | |

**Unique constraint:** (module, resource, action)

**Sample permissions:**
```sql
INSERT INTO permissions (module, resource, action, description) VALUES
('pos', 'sales', 'create', 'Create new sales order'),
('pos', 'sales', 'void', 'Void sales order'),
('pos', 'sales', 'refund', 'Process refund'),
('inventory', 'stock', 'adjust', 'Adjust stock levels'),
('finance', 'expenses', 'approve', 'Approve expense claims'),
('reports', 'sales', 'export', 'Export sales reports');
```

#### 2. roles

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| name | VARCHAR(50) | NOT NULL, UNIQUE | Role identifier |
| description | VARCHAR(200) | | Role description |
| level | INT | DEFAULT 0 | Hierarchy level (higher = more access) |
| is_system | BOOLEAN | DEFAULT false | System role (cannot be deleted) |
| is_active | BOOLEAN | DEFAULT true | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Sample roles:**
```sql
INSERT INTO roles (name, description, level, is_system) VALUES
('super_admin', 'Full system access', 100, true),
('admin', 'Outlet administrator', 80, true),
('manager', 'Store manager', 60, false),
('supervisor', 'Shift supervisor', 40, false),
('cashier', 'POS cashier', 20, false),
('inventory_staff', 'Inventory management', 30, false),
('accountant', 'Finance & accounting', 50, false);
```

#### 3. role_permissions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| role_id | BIGINT | FK → roles.id, NOT NULL | |
| permission_id | BIGINT | FK → permissions.id, NOT NULL | |
| granted_at | TIMESTAMP | DEFAULT NOW() | |
| granted_by | BIGINT | FK → users.id | Who granted this |

**Unique constraint:** (role_id, permission_id)

#### 4. users

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| full_name | VARCHAR(100) | NOT NULL | |
| email | VARCHAR(100) | NOT NULL, UNIQUE | Login email |
| phone | VARCHAR(20) | | |
| password_hash | VARCHAR(255) | NOT NULL | BCrypt hash |
| status | VARCHAR(20) | DEFAULT 'active' | active, inactive, suspended, pending |
| is_email_verified | BOOLEAN | DEFAULT false | |
| avatar_url | VARCHAR(255) | | Profile picture |
| last_login_at | TIMESTAMP | | |
| password_changed_at | TIMESTAMP | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |
| deleted_at | TIMESTAMP | | Soft delete |

**Note:** `role_id` removed - now using `user_roles` table for multi-role support.

#### 5. user_roles (Multi-Role Support)

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | FK → users.id, NOT NULL | |
| role_id | BIGINT | FK → roles.id, NOT NULL | |
| outlet_id | BIGINT | FK → outlets.id | NULL = global role |
| is_primary | BOOLEAN | DEFAULT false | Primary role for this outlet |
| assigned_at | TIMESTAMP | DEFAULT NOW() | |
| expires_at | TIMESTAMP | | Role expiration (optional) |
| assigned_by | BIGINT | FK → users.id | Who assigned this role |

**Unique constraint:** (user_id, role_id, outlet_id)

**Multi-Role Examples:**
```sql
-- John is Manager + Accountant at Outlet 1, Cashier at Outlet 2
INSERT INTO user_roles (user_id, role_id, outlet_id, is_primary) VALUES
(1, (SELECT id FROM roles WHERE name = 'manager'), 1, true),
(1, (SELECT id FROM roles WHERE name = 'accountant'), 1, false),
(1, (SELECT id FROM roles WHERE name = 'cashier'), 2, true);

-- Get all permissions for user in specific outlet
SELECT DISTINCT p.module, p.resource, p.action
FROM permissions p
JOIN role_permissions rp ON p.id = rp.permission_id
JOIN user_roles ur ON rp.role_id = ur.role_id
WHERE ur.user_id = 1 
  AND (ur.outlet_id = 1 OR ur.outlet_id IS NULL)
  AND (ur.expires_at IS NULL OR ur.expires_at > NOW());
```

#### 6. user_sessions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| role_id | BIGINT | FK → roles.id, NOT NULL | Primary role |
| full_name | VARCHAR(100) | NOT NULL | |
| email | VARCHAR(100) | NOT NULL, UNIQUE | Login email |
| phone | VARCHAR(20) | | |
| password_hash | VARCHAR(255) | NOT NULL | BCrypt hash |
| status | VARCHAR(20) | DEFAULT 'active' | active, inactive, suspended, pending |
| is_email_verified | BOOLEAN | DEFAULT false | |
| avatar_url | VARCHAR(255) | | Profile picture |
| last_login_at | TIMESTAMP | | |
| password_changed_at | TIMESTAMP | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |
| deleted_at | TIMESTAMP | | Soft delete |

#### 5. user_sessions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | FK → users.id, NOT NULL | |
| access_token | VARCHAR(500) | NOT NULL | JWT access token |
| refresh_token | VARCHAR(500) | NOT NULL | JWT refresh token |
| ip_address | VARCHAR(45) | | IPv4/IPv6 |
| user_agent | VARCHAR(500) | | Browser/device info |
| expires_at | TIMESTAMP | NOT NULL | Token expiration |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| revoked_at | TIMESTAMP | | If token was revoked |

#### 6. user_outlets

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| user_id | BIGINT | FK → users.id, NOT NULL | |
| outlet_id | BIGINT | FK → outlets.id, NOT NULL | |
| is_primary | BOOLEAN | DEFAULT false | Primary outlet |
| assigned_at | TIMESTAMP | DEFAULT NOW() | |

**Unique constraint:** (user_id, outlet_id)

---

### Event-Driven Module

For **real-time data** and **ERP scalability**, we use the **Transactional Outbox Pattern** with event sourcing.

#### Why Event-Driven for ERP?

| Requirement | Solution |
|-------------|----------|
| Real-time inventory updates | Events trigger immediate stock recalculation |
| Real-time dashboard | WebSocket pushes events to frontend |
| Async processing | Heavy tasks (reports, notifications) don't block |
| Audit trail | Events are immutable history |
| Microservices ready | Easy to split into services later |
| Consistency | Outbox pattern ensures no lost events |

#### 1. domain_events

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| event_id | UUID | NOT NULL, UNIQUE | Idempotency key |
| event_type | VARCHAR(100) | NOT NULL | order.created, inventory.updated, etc. |
| aggregate_type | VARCHAR(100) | NOT NULL | sales_order, product, inventory, etc. |
| aggregate_id | BIGINT | NOT NULL | ID of the entity |
| version | INT | DEFAULT 1 | Event version for schema evolution |
| payload | JSONB | NOT NULL | Event data |
| metadata | JSONB | | User, IP, correlation ID, etc. |
| occurred_at | TIMESTAMP | NOT NULL | When the event happened |
| created_at | TIMESTAMP | DEFAULT NOW() | |

**Event Types:**
```sql
-- Sales events
'order.created', 'order.completed', 'order.voided', 'order.refunded'

-- Inventory events  
'inventory.updated', 'inventory.low_stock', 'inventory.transfer.requested',
'inventory.transfer.completed', 'stock.received'

-- Finance events
'payment.received', 'payment.refunded', 'expense.submitted', 
'expense.approved', 'cash_session.opened', 'cash_session.closed'

-- Customer events
'customer.registered', 'customer.points_earned', 'customer.tier_changed'
```

**Sample Event:**
```json
{
  "event_id": "550e8400-e29b-41d4-a716-446655440000",
  "event_type": "order.created",
  "aggregate_type": "sales_order",
  "aggregate_id": 12345,
  "payload": {
    "order_no": "JKT01-20260329-00001",
    "outlet_id": 1,
    "customer_id": 100,
    "grand_total": 150000,
    "items": [
      {"product_id": 1, "qty": 2, "price": 50000},
      {"product_id": 3, "qty": 1, "price": 50000}
    ]
  },
  "metadata": {
    "user_id": 5,
    "ip_address": "192.168.1.100",
    "correlation_id": "req-abc123"
  },
  "occurred_at": "2026-03-29T14:30:00Z"
}
```

#### 2. event_outbox (Transactional Outbox Pattern)

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| event_id | BIGINT | FK → domain_events.id, NOT NULL | |
| event_type | VARCHAR(100) | NOT NULL | For routing |
| destination | VARCHAR(50) | NOT NULL | Queue/topic name |
| status | VARCHAR(20) | DEFAULT 'pending' | pending, sent, failed |
| retry_count | INT | DEFAULT 0 | |
| scheduled_at | TIMESTAMP | DEFAULT NOW() | When to send |
| sent_at | TIMESTAMP | | When actually sent |
| error_message | TEXT | | Last error if failed |
| created_at | TIMESTAMP | DEFAULT NOW() | |

**How Outbox Pattern Works:**
```
1. Business transaction (e.g., CreateOrder)
   └── INSERT INTO sales_orders + INSERT INTO domain_events + INSERT INTO event_outbox
       (All in same database transaction - ATOMIC)

2. Background worker polls event_outbox
   └── Reads pending events
   └── Publishes to RabbitMQ/NATS
   └── Updates status to 'sent'

3. If publish fails
   └── Retry with exponential backoff
   └── After max retries, mark as 'failed' for manual review
```

#### 3. event_subscriptions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| event_type | VARCHAR(100) | NOT NULL | Pattern: 'order.*' or 'order.created' |
| handler_name | VARCHAR(100) | NOT NULL | Handler identifier |
| endpoint | VARCHAR(255) | | Webhook URL or queue name |
| protocol | VARCHAR(20) | NOT NULL | internal, webhook, queue |
| is_active | BOOLEAN | DEFAULT true | |
| config | JSONB | | Additional config |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Sample Subscriptions:**
```sql
INSERT INTO event_subscriptions (event_type, handler_name, protocol) VALUES
('order.created', 'inventory.deduct_stock', 'internal'),
('order.created', 'finance.create_transaction', 'internal'),
('order.created', 'notification.send_receipt', 'internal'),
('order.created', 'realtime.broadcast', 'internal'),
('inventory.low_stock', 'notification.alert_manager', 'internal'),
('customer.registered', 'marketing.welcome_email', 'queue');
```

---

### Warehouse Module

#### 1. warehouses

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| outlet_id | BIGINT | FK → outlets.id | NULL = central warehouse |
| code | VARCHAR(20) | NOT NULL, UNIQUE | Warehouse code |
| name | VARCHAR(100) | NOT NULL | Warehouse name |
| type | VARCHAR(30) | NOT NULL | central, outlet, transit |
| address | TEXT | | Full address |
| phone | VARCHAR(20) | | |
| contact_person | VARCHAR(100) | | |
| is_default | BOOLEAN | DEFAULT false | Default for outlet |
| is_active | BOOLEAN | DEFAULT true | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Warehouse Types:**

| Type | Description |
|------|-------------|
| `central` | Main distribution center, not tied to outlet |
| `outlet` | Store/outlet storage |
| `transit` | Temporary storage during transfer |

#### 2. warehouse_locations

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| warehouse_id | BIGINT | FK → warehouses.id, NOT NULL | |
| code | VARCHAR(50) | NOT NULL, UNIQUE | Location code (e.g., A-01-02-03) |
| name | VARCHAR(100) | NOT NULL | Location name |
| zone | VARCHAR(30) | NOT NULL | receiving, storage, picking, packing, shipping, damaged |
| aisle | VARCHAR(20) | | Aisle identifier |
| rack | VARCHAR(20) | | Rack identifier |
| shelf | VARCHAR(20) | | Shelf identifier |
| bin | VARCHAR(20) | | Bin identifier |
| capacity | INT | | Max items capacity |
| is_active | BOOLEAN | DEFAULT true | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Location Zones:**

| Zone | Description |
|------|-------------|
| `receiving` | Where goods are received from suppliers |
| `storage` | Main storage area |
| `picking` | Area for order picking |
| `packing` | Packing and preparation area |
| `shipping` | Ready for shipment |
| `damaged` | Damaged/returned goods |

#### 3. warehouse_stocks

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| location_id | BIGINT | FK → warehouse_locations.id, NOT NULL | |
| product_id | BIGINT | FK → products.id, NOT NULL | |
| variant_id | BIGINT | FK → product_variants.id | |
| qty_on_hand | DECIMAL(15,4) | NOT NULL, DEFAULT 0 | |
| qty_reserved | DECIMAL(15,4) | DEFAULT 0 | Reserved for orders |
| qty_available | DECIMAL(15,4) | GENERATED | on_hand - reserved |
| min_qty | DECIMAL(15,4) | | Minimum stock level |
| max_qty | DECIMAL(15,4) | | Maximum stock level |
| batch_no | VARCHAR(50) | | Batch/lot number |
| expiry_date | DATE | | Product expiry |
| last_count_at | TIMESTAMP | | Last stock count |
| updated_at | TIMESTAMP | | |

**Unique constraint:** (location_id, product_id, variant_id, batch_no)

#### 4. stock_transfers

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| transfer_no | VARCHAR(50) | NOT NULL, UNIQUE | Transfer number |
| from_warehouse_id | BIGINT | FK → warehouses.id, NOT NULL | Source |
| to_warehouse_id | BIGINT | FK → warehouses.id, NOT NULL | Destination |
| created_by | BIGINT | FK → users.id, NOT NULL | |
| approved_by | BIGINT | FK → users.id | |
| status | VARCHAR(20) | DEFAULT 'draft' | draft, pending, approved, in_transit, completed, cancelled |
| reason | VARCHAR(200) | | Transfer reason |
| transfer_date | DATE | NOT NULL | Scheduled transfer date |
| received_date | DATE | | Actual received date |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Transfer Workflow:**
```
draft → pending → approved → in_transit → completed
                    ↓
                cancelled
```

#### 5. stock_transfer_items

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| transfer_id | BIGINT | FK → stock_transfers.id, NOT NULL | |
| product_id | BIGINT | FK → products.id, NOT NULL | |
| variant_id | BIGINT | FK → product_variants.id | |
| qty_requested | DECIMAL(15,4) | NOT NULL | Requested quantity |
| qty_sent | DECIMAL(15,4) | DEFAULT 0 | Actually sent |
| qty_received | DECIMAL(15,4) | DEFAULT 0 | Actually received |
| notes | TEXT | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |

#### 6. goods_receipts

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| purchase_order_id | BIGINT | FK → purchase_orders.id, NOT NULL | |
| warehouse_id | BIGINT | FK → warehouses.id, NOT NULL | |
| received_by | BIGINT | FK → users.id, NOT NULL | |
| receipt_no | VARCHAR(50) | NOT NULL, UNIQUE | Receipt number |
| receipt_date | DATE | NOT NULL | |
| status | VARCHAR(20) | DEFAULT 'draft' | draft, completed |
| notes | TEXT | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

#### 7. goods_receipt_items

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| goods_receipt_id | BIGINT | FK → goods_receipts.id, NOT NULL | |
| po_item_id | BIGINT | FK → purchase_order_items.id | |
| product_id | BIGINT | FK → products.id, NOT NULL | |
| variant_id | BIGINT | FK → product_variants.id | |
| location_id | BIGINT | FK → warehouse_locations.id | Storage location |
| qty_received | DECIMAL(15,4) | NOT NULL | Accepted quantity |
| qty_rejected | DECIMAL(15,4) | DEFAULT 0 | Rejected quantity |
| reject_reason | VARCHAR(200) | | |
| batch_no | VARCHAR(50) | | |
| expiry_date | DATE | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |

---

### Finance Module

#### 1. financial_transactions (Transaction Ledger)

The **central ledger** for all money movements. Every IN/OUT transaction is recorded here for easy tracking and reconciliation.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| outlet_id | BIGINT | FK → outlets.id, NOT NULL | Which outlet |
| user_id | BIGINT | FK → users.id, NOT NULL | Who created |
| cash_session_id | BIGINT | FK → cash_sessions.id | Active cash session |
| payment_method_id | BIGINT | FK → payment_methods.id | Payment method used |
| transaction_no | VARCHAR(50) | NOT NULL, UNIQUE | Transaction number |
| transaction_date | TIMESTAMP | NOT NULL | When it happened |
| transaction_type | VARCHAR(30) | NOT NULL | See types below |
| direction | VARCHAR(10) | NOT NULL | IN or OUT |
| amount | DECIMAL(15,2) | NOT NULL | Transaction amount |
| fee_amount | DECIMAL(15,2) | DEFAULT 0 | Payment fees |
| net_amount | DECIMAL(15,2) | NOT NULL | amount - fee_amount |
| balance_before | DECIMAL(15,2) | | Balance before transaction |
| balance_after | DECIMAL(15,2) | | Balance after transaction |
| reference_type | VARCHAR(50) | NOT NULL | sales_order, purchase_order, expense, etc. |
| reference_id | BIGINT | NOT NULL | Reference record ID |
| counterparty_name | VARCHAR(100) | | Customer/Supplier name |
| description | VARCHAR(200) | | Transaction description |
| status | VARCHAR(20) | DEFAULT 'completed' | pending, completed, cancelled, reversed |
| is_reconciled | BOOLEAN | DEFAULT false | Bank reconciliation status |
| reconciled_at | TIMESTAMP | | When reconciled |
| reconciled_by | BIGINT | FK → users.id | Who reconciled |
| metadata | JSONB | | Additional data |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Transaction Types:**

| Type | Direction | Description | Reference Type |
|------|-----------|-------------|----------------|
| SALE | IN | POS sales revenue | sales_order |
| SALE_REFUND | OUT | Customer refund | sales_order |
| PURCHASE_PAYMENT | OUT | Pay supplier | purchase_order |
| PURCHASE_RETURN | IN | Supplier refund | purchase_order |
| EXPENSE | OUT | Business expense | expense |
| CASH_IN | IN | Cash deposit/float | cash_movement |
| CASH_OUT | OUT | Cash withdrawal | cash_movement |
| TRANSFER_IN | IN | Transfer from another outlet | transfer |
| TRANSFER_OUT | OUT | Transfer to another outlet | transfer |
| ADJUSTMENT_IN | IN | Manual positive adjustment | adjustment |
| ADJUSTMENT_OUT | OUT | Manual negative adjustment | adjustment |

**Sample Transaction Flow:**

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                         TRANSACTION LEDGER FLOW                              │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  SALE (POS)                                                                  │
│  ┌─────────────┐    creates    ┌─────────────────────┐                      │
│  │ SalesOrder  │──────────────▶│ financial_txn (IN)  │                      │
│  │ #SO-001     │               │ type: SALE          │                      │
│  │ Rp 100,000  │               │ amount: 100,000     │                      │
│  └─────────────┘               │ ref: sales_order/1  │                      │
│                                └─────────────────────┘                      │
│                                                                              │
│  PURCHASE PAYMENT                                                            │
│  ┌─────────────┐    creates    ┌─────────────────────┐                      │
│  │ PO Payment  │──────────────▶│ financial_txn (OUT) │                      │
│  │ #PO-001     │               │ type: PURCHASE_PAY  │                      │
│  │ Rp 500,000  │               │ amount: 500,000     │                      │
│  └─────────────┘               │ ref: purchase_order │                      │
│                                └─────────────────────┘                      │
│                                                                              │
│  EXPENSE                                                                     │
│  ┌─────────────┐    creates    ┌─────────────────────┐                      │
│  │ Expense     │──────────────▶│ financial_txn (OUT) │                      │
│  │ #EXP-001    │               │ type: EXPENSE       │                      │
│  │ Rp 50,000   │               │ amount: 50,000      │                      │
│  └─────────────┘               │ ref: expense/1      │                      │
│                                └─────────────────────┘                      │
│                                                                              │
└─────────────────────────────────────────────────────────────────────────────┘
```

**Sample Queries:**

```sql
-- Daily transaction summary
SELECT 
    transaction_date::date as date,
    direction,
    transaction_type,
    COUNT(*) as count,
    SUM(amount) as total_amount,
    SUM(net_amount) as total_net
FROM financial_transactions
WHERE outlet_id = 1 
    AND transaction_date >= CURRENT_DATE
GROUP BY transaction_date::date, direction, transaction_type
ORDER BY date, direction;

-- Cash flow report (IN vs OUT)
SELECT 
    direction,
    SUM(net_amount) as total
FROM financial_transactions
WHERE outlet_id = 1 
    AND transaction_date BETWEEN '2026-03-01' AND '2026-03-31'
    AND status = 'completed'
GROUP BY direction;

-- Unreconciled transactions
SELECT * FROM financial_transactions
WHERE is_reconciled = false 
    AND payment_method_id IN (SELECT id FROM payment_methods WHERE type = 'bank_transfer')
ORDER BY transaction_date;
```

#### 2. payment_methods

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| outlet_id | BIGINT | FK → outlets.id | NULL = global |
| code | VARCHAR(50) | NOT NULL, UNIQUE | Method code |
| name | VARCHAR(100) | NOT NULL | Display name |
| type | VARCHAR(30) | NOT NULL | cash, card, bank_transfer, ewallet, qris |
| fee_percentage | DECIMAL(5,2) | DEFAULT 0 | Fee as percentage |
| fee_fixed | DECIMAL(15,2) | DEFAULT 0 | Fixed fee amount |
| is_active | BOOLEAN | DEFAULT true | |
| sort_order | INT | DEFAULT 0 | Display order |
| settings | JSONB | | Gateway settings |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Sample Payment Methods:**
```sql
INSERT INTO payment_methods (code, name, type, fee_percentage, fee_fixed) VALUES
('CASH', 'Cash', 'cash', 0, 0),
('CARD_DEBIT', 'Debit Card', 'card', 1.5, 0),
('CARD_CREDIT', 'Credit Card', 'card', 2.5, 0),
('BANK_BCA', 'BCA Transfer', 'bank_transfer', 0, 6500),
('BANK_MANDIRI', 'Mandiri Transfer', 'bank_transfer', 0, 6500),
('QRIS', 'QRIS', 'qris', 0.7, 0),
('GOPAY', 'GoPay', 'ewallet', 1.5, 0),
('OVO', 'OVO', 'ewallet', 1.5, 0),
('DANA', 'DANA', 'ewallet', 1.5, 0);
```

#### 3. chart_of_accounts

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| parent_id | BIGINT | FK → chart_of_accounts.id | Parent account |
| code | VARCHAR(20) | NOT NULL, UNIQUE | Account code (e.g., 1-1001) |
| name | VARCHAR(100) | NOT NULL | Account name |
| account_type | VARCHAR(30) | NOT NULL | asset, liability, equity, revenue, expense |
| normal_balance | VARCHAR(20) | NOT NULL | debit, credit |
| description | TEXT | | |
| is_active | BOOLEAN | DEFAULT true | |
| is_system | BOOLEAN | DEFAULT false | System account (protected) |
| level | INT | DEFAULT 1 | Hierarchy level |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Sample Chart of Accounts:**
```sql
-- Assets (1xxxx)
INSERT INTO chart_of_accounts (code, name, account_type, normal_balance, level) VALUES
('1-0000', 'Assets', 'asset', 'debit', 1),
('1-1000', 'Current Assets', 'asset', 'debit', 2),
('1-1001', 'Cash on Hand', 'asset', 'debit', 3),
('1-1002', 'Cash in Bank', 'asset', 'debit', 3),
('1-1003', 'Accounts Receivable', 'asset', 'debit', 3),
('1-1004', 'Inventory', 'asset', 'debit', 3),

-- Liabilities (2xxxx)
('2-0000', 'Liabilities', 'liability', 'credit', 1),
('2-1000', 'Current Liabilities', 'liability', 'credit', 2),
('2-1001', 'Accounts Payable', 'liability', 'credit', 3),
('2-1002', 'Tax Payable', 'liability', 'credit', 3),

-- Equity (3xxxx)
('3-0000', 'Equity', 'equity', 'credit', 1),
('3-1001', 'Retained Earnings', 'equity', 'credit', 2),

-- Revenue (4xxxx)
('4-0000', 'Revenue', 'revenue', 'credit', 1),
('4-1001', 'Sales Revenue', 'revenue', 'credit', 2),
('4-1002', 'Service Revenue', 'revenue', 'credit', 2),

-- Expenses (5xxxx)
('5-0000', 'Expenses', 'expense', 'debit', 1),
('5-1001', 'Cost of Goods Sold', 'expense', 'debit', 2),
('5-1002', 'Salary Expense', 'expense', 'debit', 2),
('5-1003', 'Rent Expense', 'expense', 'debit', 2),
('5-1004', 'Utilities Expense', 'expense', 'debit', 2);
```

#### 2. journal_entries

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| entry_no | VARCHAR(50) | NOT NULL, UNIQUE | Journal entry number |
| entry_date | DATE | NOT NULL | Transaction date |
| reference_type | VARCHAR(50) | | sales_order, purchase_order, expense, etc. |
| reference_id | BIGINT | | Reference ID |
| description | VARCHAR(200) | | Entry description |
| total_debit | DECIMAL(15,2) | NOT NULL | Total debit amount |
| total_credit | DECIMAL(15,2) | NOT NULL | Total credit amount |
| status | VARCHAR(20) | DEFAULT 'posted' | draft, posted, reversed |
| created_by | BIGINT | FK → users.id | |
| approved_by | BIGINT | FK → users.id | |
| approved_at | TIMESTAMP | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Constraint:** total_debit = total_credit (balanced entry)

#### 3. journal_lines

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| journal_entry_id | BIGINT | FK → journal_entries.id, NOT NULL | |
| account_id | BIGINT | FK → chart_of_accounts.id, NOT NULL | |
| description | VARCHAR(200) | | Line description |
| debit_amount | DECIMAL(15,2) | DEFAULT 0 | |
| credit_amount | DECIMAL(15,2) | DEFAULT 0 | |
| outlet_id | BIGINT | FK → outlets.id | For multi-outlet tracking |
| created_at | TIMESTAMP | DEFAULT NOW() | |

**Sample Journal Entry (Sales):**
```sql
-- When a sale of Rp 100,000 is made with cash
INSERT INTO journal_entries (entry_no, entry_date, reference_type, reference_id, description, total_debit, total_credit)
VALUES ('JE-2026-0001', '2026-03-29', 'sales_order', 1234, 'Sales Order #JKT01-20260329-00001', 111000, 111000);

INSERT INTO journal_lines (journal_entry_id, account_id, description, debit_amount, credit_amount) VALUES
(1, (SELECT id FROM chart_of_accounts WHERE code = '1-1001'), 'Cash received', 111000, 0),
(1, (SELECT id FROM chart_of_accounts WHERE code = '4-1001'), 'Sales revenue', 0, 100000),
(1, (SELECT id FROM chart_of_accounts WHERE code = '2-1002'), 'VAT 11%', 0, 11000);
```

#### 4. cash_registers

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| outlet_id | BIGINT | FK → outlets.id, NOT NULL | |
| name | VARCHAR(50) | NOT NULL | Register name |
| code | VARCHAR(50) | NOT NULL, UNIQUE | Register code |
| status | VARCHAR(20) | DEFAULT 'available' | available, in_use, maintenance |
| is_active | BOOLEAN | DEFAULT true | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

#### 5. cash_sessions

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| cash_register_id | BIGINT | FK → cash_registers.id, NOT NULL | |
| user_id | BIGINT | FK → users.id, NOT NULL | Cashier |
| session_no | VARCHAR(50) | NOT NULL, UNIQUE | Session number |
| opening_amount | DECIMAL(15,2) | NOT NULL | Starting cash |
| closing_amount | DECIMAL(15,2) | | Actual cash at close |
| expected_amount | DECIMAL(15,2) | | System calculated |
| difference | DECIMAL(15,2) | | closing - expected |
| status | VARCHAR(20) | DEFAULT 'open' | open, closed |
| opened_at | TIMESTAMP | DEFAULT NOW() | |
| closed_at | TIMESTAMP | | |
| closing_notes | TEXT | | |
| closed_by | BIGINT | FK → users.id | Supervisor who closed |

#### 6. cash_movements

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| cash_session_id | BIGINT | FK → cash_sessions.id, NOT NULL | |
| movement_type | VARCHAR(30) | NOT NULL | cash_in, cash_out, sale, refund, float |
| amount | DECIMAL(15,2) | NOT NULL | |
| description | VARCHAR(200) | | |
| reference_type | VARCHAR(50) | | sales_order, expense, etc. |
| reference_id | BIGINT | | |
| created_by | BIGINT | FK → users.id | |
| created_at | TIMESTAMP | DEFAULT NOW() | |

#### 7. expense_categories

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| coa_id | BIGINT | FK → chart_of_accounts.id | Maps to COA |
| name | VARCHAR(100) | NOT NULL | Category name |
| code | VARCHAR(50) | NOT NULL, UNIQUE | Category code |
| description | TEXT | | |
| is_active | BOOLEAN | DEFAULT true | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

#### 8. expenses

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| outlet_id | BIGINT | FK → outlets.id, NOT NULL | |
| category_id | BIGINT | FK → expense_categories.id, NOT NULL | |
| user_id | BIGINT | FK → users.id, NOT NULL | Submitted by |
| expense_no | VARCHAR(50) | NOT NULL, UNIQUE | Expense number |
| expense_date | DATE | NOT NULL | |
| amount | DECIMAL(15,2) | NOT NULL | |
| tax_amount | DECIMAL(15,2) | DEFAULT 0 | |
| description | VARCHAR(200) | NOT NULL | |
| receipt_url | VARCHAR(255) | | Receipt image |
| status | VARCHAR(20) | DEFAULT 'pending' | pending, approved, rejected, paid |
| approved_by | BIGINT | FK → users.id | |
| approved_at | TIMESTAMP | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

#### 9. tax_configs

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| name | VARCHAR(50) | NOT NULL | Tax name |
| code | VARCHAR(20) | NOT NULL, UNIQUE | Tax code |
| rate | DECIMAL(5,2) | NOT NULL | Tax rate (e.g., 11.00 for 11%) |
| type | VARCHAR(20) | NOT NULL | vat, service, withholding |
| is_inclusive | BOOLEAN | DEFAULT false | Price includes tax |
| is_active | BOOLEAN | DEFAULT true | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

---

### Core Tables

#### 1. roles

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | Auto-increment ID |
| name | VARCHAR(50) | NOT NULL, UNIQUE | Role name |
| permissions | JSONB | | Permission map |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

**Sample permissions JSONB:**
```json
{
  "products": ["create", "read", "update", "delete"],
  "sales": ["create", "read", "void"],
  "reports": ["read"],
  "settings": []
}
```

#### 2. users

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | Auto-increment ID |
| role_id | BIGINT | FK → roles.id | User role |
| outlet_id | BIGINT | FK → outlets.id | Assigned outlet |
| full_name | VARCHAR(100) | NOT NULL | User's name |
| email | VARCHAR(100) | NOT NULL, UNIQUE | Login email |
| phone | VARCHAR(20) | | |
| password_hash | VARCHAR(255) | NOT NULL | BCrypt hash |
| status | VARCHAR(10) | DEFAULT 'active' | active, inactive, suspended |
| last_login_at | TIMESTAMP | | |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |
| deleted_at | TIMESTAMP | | Soft delete |

#### 3. products

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| category_id | BIGINT | FK → categories.id | |
| sku | VARCHAR(50) | NOT NULL, UNIQUE | Stock Keeping Unit |
| barcode | VARCHAR(100) | UNIQUE | Barcode/EAN |
| name | VARCHAR(200) | NOT NULL | Product name |
| description | TEXT | | |
| base_price | DECIMAL(15,2) | NOT NULL | Selling price |
| cost_price | DECIMAL(15,2) | | Purchase cost |
| unit | VARCHAR(20) | DEFAULT 'pcs' | pcs, kg, liter, etc. |
| track_inventory | BOOLEAN | DEFAULT true | Enable stock tracking |
| is_active | BOOLEAN | DEFAULT true | |
| attributes | JSONB | | Custom attributes |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |
| deleted_at | TIMESTAMP | | Soft delete |

#### 4. sales_orders

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | BIGSERIAL | PK | |
| outlet_id | BIGINT | FK, NOT NULL | |
| user_id | BIGINT | FK, NOT NULL | Cashier |
| customer_id | BIGINT | FK | Optional customer |
| order_no | VARCHAR(50) | NOT NULL, UNIQUE | Generated order number |
| order_type | VARCHAR(20) | DEFAULT 'dine_in' | dine_in, takeaway, delivery |
| status | VARCHAR(20) | DEFAULT 'completed' | pending, completed, void, refunded |
| order_time | TIMESTAMP | DEFAULT NOW() | |
| subtotal | DECIMAL(15,2) | NOT NULL | Sum of line items |
| discount_total | DECIMAL(15,2) | DEFAULT 0 | |
| tax_total | DECIMAL(15,2) | DEFAULT 0 | |
| service_charge | DECIMAL(15,2) | DEFAULT 0 | |
| grand_total | DECIMAL(15,2) | NOT NULL | Final amount |
| amount_paid | DECIMAL(15,2) | | |
| change_amount | DECIMAL(15,2) | | |
| notes | TEXT | | |
| metadata | JSONB | | Additional data |
| created_at | TIMESTAMP | DEFAULT NOW() | |
| updated_at | TIMESTAMP | | |

### Indexes

```sql
-- Users
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_outlet ON users(outlet_id);
CREATE INDEX idx_users_role ON users(role_id);

-- Products
CREATE INDEX idx_products_category ON products(category_id);
CREATE INDEX idx_products_sku ON products(sku);
CREATE INDEX idx_products_barcode ON products(barcode);
CREATE INDEX idx_products_name ON products USING gin(to_tsvector('english', name));

-- Inventory
CREATE UNIQUE INDEX idx_inventory_outlet_product ON inventories(outlet_id, product_id);
CREATE INDEX idx_inventory_low_stock ON inventories(outlet_id) WHERE qty_on_hand <= reorder_level;

-- Sales Orders
CREATE INDEX idx_sales_orders_outlet ON sales_orders(outlet_id);
CREATE INDEX idx_sales_orders_customer ON sales_orders(customer_id);
CREATE INDEX idx_sales_orders_order_time ON sales_orders(order_time);
CREATE INDEX idx_sales_orders_status ON sales_orders(status);

-- Stock Movements
CREATE INDEX idx_stock_movements_product ON stock_movements(product_id);
CREATE INDEX idx_stock_movements_outlet ON stock_movements(outlet_id);
CREATE INDEX idx_stock_movements_created ON stock_movements(created_at);

-- Financial Transactions (Transaction Ledger)
CREATE INDEX idx_fin_txn_outlet ON financial_transactions(outlet_id);
CREATE INDEX idx_fin_txn_date ON financial_transactions(transaction_date);
CREATE INDEX idx_fin_txn_type ON financial_transactions(transaction_type);
CREATE INDEX idx_fin_txn_direction ON financial_transactions(direction);
CREATE INDEX idx_fin_txn_reference ON financial_transactions(reference_type, reference_id);
CREATE INDEX idx_fin_txn_session ON financial_transactions(cash_session_id);
CREATE INDEX idx_fin_txn_status ON financial_transactions(status);
CREATE INDEX idx_fin_txn_unreconciled ON financial_transactions(outlet_id) 
    WHERE is_reconciled = false AND status = 'completed';

-- For daily reports
CREATE INDEX idx_fin_txn_daily ON financial_transactions(outlet_id, transaction_date::date, direction);

-- Payment Methods
CREATE INDEX idx_payment_methods_outlet ON payment_methods(outlet_id);
CREATE INDEX idx_payment_methods_type ON payment_methods(type);

-- Warehouses
CREATE INDEX idx_warehouses_outlet ON warehouses(outlet_id);
CREATE INDEX idx_warehouses_type ON warehouses(type);

-- Warehouse Locations
CREATE INDEX idx_wh_locations_warehouse ON warehouse_locations(warehouse_id);
CREATE INDEX idx_wh_locations_zone ON warehouse_locations(zone);

-- Warehouse Stocks
CREATE INDEX idx_wh_stocks_location ON warehouse_stocks(location_id);
CREATE INDEX idx_wh_stocks_product ON warehouse_stocks(product_id, variant_id);
CREATE UNIQUE INDEX idx_wh_stocks_unique ON warehouse_stocks(location_id, product_id, variant_id, batch_no);
CREATE INDEX idx_wh_stocks_low ON warehouse_stocks(location_id) WHERE qty_on_hand <= min_qty;
CREATE INDEX idx_wh_stocks_expiry ON warehouse_stocks(expiry_date) WHERE expiry_date IS NOT NULL;

-- Stock Transfers
CREATE INDEX idx_stock_transfers_from ON stock_transfers(from_warehouse_id);
CREATE INDEX idx_stock_transfers_to ON stock_transfers(to_warehouse_id);
CREATE INDEX idx_stock_transfers_status ON stock_transfers(status);
CREATE INDEX idx_stock_transfers_date ON stock_transfers(transfer_date);

-- Goods Receipts
CREATE INDEX idx_goods_receipts_po ON goods_receipts(purchase_order_id);
CREATE INDEX idx_goods_receipts_warehouse ON goods_receipts(warehouse_id);
CREATE INDEX idx_goods_receipts_date ON goods_receipts(receipt_date);

-- Audit Logs
CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_entity ON audit_logs(entity_type, entity_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at);
```

## Movement Types

| Type | Description | Example |
|------|-------------|---------|
| IN_PURCHASE | Stock from purchase order | Receiving goods |
| OUT_SALE | Stock reduction from sale | POS transaction |
| IN_RETURN | Customer return | Refund |
| OUT_DAMAGE | Damaged goods write-off | Broken items |
| IN_ADJUSTMENT | Manual increase | Stock count correction |
| OUT_ADJUSTMENT | Manual decrease | Stock count correction |
| IN_TRANSFER | Transfer from another outlet | Inter-store transfer |
| OUT_TRANSFER | Transfer to another outlet | Inter-store transfer |

## Order Number Format

```
{OUTLET_CODE}-{YYYYMMDD}-{SEQUENCE}
Example: JKT01-20260329-00001
```

## Data Retention Policy

| Data Type | Retention Period | Action |
|-----------|------------------|--------|
| Sales transactions | 7 years | Archive to cold storage |
| Audit logs | 2 years | Delete |
| Soft-deleted records | 90 days | Hard delete |
| Session data | 30 days | Auto-expire |

## Partitioning Strategy

For high-volume tables, use PostgreSQL table partitioning:

```sql
-- Partition sales_orders by month
CREATE TABLE sales_orders (
    id BIGSERIAL,
    order_time TIMESTAMP NOT NULL,
    -- ... other columns
) PARTITION BY RANGE (order_time);

CREATE TABLE sales_orders_2026_01 PARTITION OF sales_orders
    FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');

CREATE TABLE sales_orders_2026_02 PARTITION OF sales_orders
    FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
-- ... continue for each month
```

