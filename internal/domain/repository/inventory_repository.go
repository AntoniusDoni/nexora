package repository

import (
	"context"
	"time"

	"github.com/your-org/nexora/internal/domain/entity"
)

// InventoryRepository defines the interface for inventory data access
type InventoryRepository interface {
	// CRUD operations
	Create(ctx context.Context, inventory *entity.Inventory) error
	GetByID(ctx context.Context, id string) (*entity.Inventory, error)
	Update(ctx context.Context, inventory *entity.Inventory) error

	// Query operations
	List(ctx context.Context, filter InventoryFilter) ([]entity.Inventory, int64, error)
	GetByProduct(ctx context.Context, outletID, productID string, variantID *string) (*entity.Inventory, error)
	GetByOutlet(ctx context.Context, outletID string) ([]entity.Inventory, error)
	GetLowStock(ctx context.Context, outletID string) ([]entity.Inventory, error)
	GetOutOfStock(ctx context.Context, outletID string) ([]entity.Inventory, error)

	// Stock operations
	UpdateQty(ctx context.Context, id string, qtyOnHand, qtyReserved float64) error
	IncrementQty(ctx context.Context, id string, qty float64) error
	DecrementQty(ctx context.Context, id string, qty float64) error
	ReserveQty(ctx context.Context, id string, qty float64) error
	ReleaseQty(ctx context.Context, id string, qty float64) error
	UpdateLastCount(ctx context.Context, id string, countedAt time.Time) error

	// Upsert - create if not exists, update if exists
	Upsert(ctx context.Context, inventory *entity.Inventory) error

	// Stock movement operations
	CreateMovement(ctx context.Context, movement *entity.StockMovement) error
	GetMovementByID(ctx context.Context, id string) (*entity.StockMovement, error)
	ListMovements(ctx context.Context, filter StockMovementFilter) ([]entity.StockMovement, int64, error)
}

// InventoryFilter for filtering inventory queries
type InventoryFilter struct {
	OutletID    string
	WarehouseID string
	ProductID   string
	CategoryID  string
	Search      string
	LowStock    bool
	OutOfStock  bool
	Limit       int
	Offset      int
	SortBy      string
	SortDir     string
}

// StockMovementRepository defines the interface for stock movement data access
type StockMovementRepository interface {
	// Create operations
	Create(ctx context.Context, movement *entity.StockMovement) error
	CreateBatch(ctx context.Context, movements []entity.StockMovement) error

	// Query operations
	GetByID(ctx context.Context, id string) (*entity.StockMovement, error)
	List(ctx context.Context, filter StockMovementFilter) ([]entity.StockMovement, int64, error)
	GetByReference(ctx context.Context, refType string, refID string) ([]entity.StockMovement, error)
	GetByProduct(ctx context.Context, outletID, productID string, limit int) ([]entity.StockMovement, error)
}

// StockMovementFilter for filtering stock movement queries
type StockMovementFilter struct {
	OutletID      string
	WarehouseID   string
	ProductID     string
	MovementType  string
	ReferenceType string
	StartDate     *time.Time
	EndDate       *time.Time
	Limit         int
	Offset        int
	SortBy        string
	SortDir       string
}
