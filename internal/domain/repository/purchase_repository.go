package repository

import (
	"context"
	"time"

	"github.com/your-org/nexora/internal/domain/entity"
)

// PurchaseRequestRepository defines the interface for PR data access
type PurchaseRequestRepository interface {
	// CRUD operations
	Create(ctx context.Context, pr *entity.PurchaseRequest) error
	GetByID(ctx context.Context, id string) (*entity.PurchaseRequest, error)
	GetByPRNo(ctx context.Context, prNo string) (*entity.PurchaseRequest, error)
	Update(ctx context.Context, pr *entity.PurchaseRequest) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter PurchaseRequestFilter) ([]entity.PurchaseRequest, int64, error)

	// Status operations
	UpdateStatus(ctx context.Context, id string, status entity.PurchaseRequestStatus) error

	// Number generation
	GeneratePRNo(ctx context.Context, outletID string) (string, error)
}

// PurchaseRequestFilter for filtering PR queries
type PurchaseRequestFilter struct {
	OutletID    string
	Status      string
	Priority    string
	RequestedBy string
	StartDate   *time.Time
	EndDate     *time.Time
	Search      string
	Limit       int
	Offset      int
	SortBy      string
	SortDir     string
}

// PurchaseRequestItemRepository defines the interface for PR item data access
type PurchaseRequestItemRepository interface {
	Create(ctx context.Context, item *entity.PurchaseRequestItem) error
	CreateBatch(ctx context.Context, items []entity.PurchaseRequestItem) error
	Update(ctx context.Context, item *entity.PurchaseRequestItem) error
	Delete(ctx context.Context, id string) error
	DeleteByPRID(ctx context.Context, prID string) error
	GetByPRID(ctx context.Context, prID string) ([]entity.PurchaseRequestItem, error)
}

// PurchaseOrderRepository defines the interface for PO data access
type PurchaseOrderRepository interface {
	// CRUD operations
	Create(ctx context.Context, po *entity.PurchaseOrder) error
	GetByID(ctx context.Context, id string) (*entity.PurchaseOrder, error)
	GetByPONo(ctx context.Context, poNo string) (*entity.PurchaseOrder, error)
	Update(ctx context.Context, po *entity.PurchaseOrder) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter PurchaseOrderFilter) ([]entity.PurchaseOrder, int64, error)

	// Status operations
	UpdateStatus(ctx context.Context, id string, status entity.PurchaseOrderStatus) error

	// Number generation
	GeneratePONo(ctx context.Context, outletID string) (string, error)
}

// PurchaseOrderFilter for filtering PO queries
type PurchaseOrderFilter struct {
	SupplierID  string
	OutletID    string
	WarehouseID string
	Status      string
	StartDate   *time.Time
	EndDate     *time.Time
	Search      string
	Limit       int
	Offset      int
	SortBy      string
	SortDir     string
}

// PurchaseOrderItemRepository defines the interface for PO item data access
type PurchaseOrderItemRepository interface {
	Create(ctx context.Context, item *entity.PurchaseOrderItem) error
	CreateBatch(ctx context.Context, items []entity.PurchaseOrderItem) error
	Update(ctx context.Context, item *entity.PurchaseOrderItem) error
	Delete(ctx context.Context, id string) error
	DeleteByPOID(ctx context.Context, poID string) error
	GetByPOID(ctx context.Context, poID string) ([]entity.PurchaseOrderItem, error)
	UpdateReceivedQty(ctx context.Context, id string, qtyReceived float64) error
}

// SupplierRepository defines the interface for supplier data access
type SupplierRepository interface {
	// CRUD operations
	Create(ctx context.Context, supplier *entity.Supplier) error
	GetByID(ctx context.Context, id string) (*entity.Supplier, error)
	GetByCode(ctx context.Context, code string) (*entity.Supplier, error)
	Update(ctx context.Context, supplier *entity.Supplier) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter SupplierFilter) ([]entity.Supplier, int64, error)
	GetAll(ctx context.Context) ([]entity.Supplier, error)
	ExistsByCode(ctx context.Context, code string) (bool, error)
}

// SupplierFilter for filtering supplier queries
type SupplierFilter struct {
	Search   string
	IsActive *bool
	Limit    int
	Offset   int
	SortBy   string
	SortDir  string
}
