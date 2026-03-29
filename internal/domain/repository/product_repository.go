package repository

import (
	"context"

	"github.com/your-org/nexora/internal/domain/entity"
)

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	// CRUD operations
	Create(ctx context.Context, product *entity.Product) error
	GetByID(ctx context.Context, id string) (*entity.Product, error)
	GetBySKU(ctx context.Context, sku string) (*entity.Product, error)
	GetByBarcode(ctx context.Context, barcode string) (*entity.Product, error)
	Update(ctx context.Context, product *entity.Product) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter ProductFilter) ([]entity.Product, int64, error)
	GetByIDs(ctx context.Context, ids []string) ([]entity.Product, error)
	ExistsBySKU(ctx context.Context, sku string) (bool, error)
	ExistsByBarcode(ctx context.Context, barcode string) (bool, error)

	// Variant operations
	CreateVariant(ctx context.Context, variant *entity.ProductVariant) error
	GetVariantByID(ctx context.Context, id string) (*entity.ProductVariant, error)
	UpdateVariant(ctx context.Context, variant *entity.ProductVariant) error
	DeleteVariant(ctx context.Context, id string) error
}

// ProductFilter for filtering product queries
type ProductFilter struct {
	Search     string
	CategoryID *string
	IsActive   *bool
	MinPrice   float64
	MaxPrice   float64
	HasStock   *bool
	OutletID   string
	Limit      int
	Offset     int
	SortBy     string
	SortDir    string
}

// CategoryRepository defines the interface for category data access
type CategoryRepository interface {
	// CRUD operations
	Create(ctx context.Context, category *entity.Category) error
	GetByID(ctx context.Context, id string) (*entity.Category, error)
	GetBySlug(ctx context.Context, slug string) (*entity.Category, error)
	Update(ctx context.Context, category *entity.Category) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter CategoryFilter) ([]entity.Category, int64, error)
	GetAll(ctx context.Context) ([]entity.Category, error)
	ExistsBySlug(ctx context.Context, slug string) (bool, error)
}

// CategoryFilter for filtering category queries
type CategoryFilter struct {
	Search   string
	ParentID *string
	IsActive *bool
	Limit    int
	Offset   int
}
