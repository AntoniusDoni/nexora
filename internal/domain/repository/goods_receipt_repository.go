package repository

import (
	"context"
	"time"

	"github.com/your-org/nexora/internal/domain/entity"
)

// GoodsReceiptRepository defines the interface for GR data access
type GoodsReceiptRepository interface {
	// CRUD operations
	Create(ctx context.Context, gr *entity.GoodsReceipt) error
	GetByID(ctx context.Context, id string) (*entity.GoodsReceipt, error)
	GetByReceiptNo(ctx context.Context, receiptNo string) (*entity.GoodsReceipt, error)
	Update(ctx context.Context, gr *entity.GoodsReceipt) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter GoodsReceiptFilter) ([]entity.GoodsReceipt, int64, error)
	GetByPOID(ctx context.Context, poID string) ([]entity.GoodsReceipt, error)

	// Status operations
	UpdateStatus(ctx context.Context, id string, status entity.GoodsReceiptStatus) error

	// Number generation
	GenerateReceiptNo(ctx context.Context, warehouseID string) (string, error)
}

// GoodsReceiptFilter for filtering GR queries
type GoodsReceiptFilter struct {
	PurchaseOrderID string
	WarehouseID     string
	Status          string
	ReceivedBy      string
	StartDate       *time.Time
	EndDate         *time.Time
	Search          string
	Limit           int
	Offset          int
	SortBy          string
	SortDir         string
}

// GoodsReceiptItemRepository defines the interface for GR item data access
type GoodsReceiptItemRepository interface {
	Create(ctx context.Context, item *entity.GoodsReceiptItem) error
	CreateBatch(ctx context.Context, items []entity.GoodsReceiptItem) error
	Update(ctx context.Context, item *entity.GoodsReceiptItem) error
	Delete(ctx context.Context, id int64) error
	DeleteByGRID(ctx context.Context, grID int64) error
	GetByGRID(ctx context.Context, grID int64) ([]entity.GoodsReceiptItem, error)
}
