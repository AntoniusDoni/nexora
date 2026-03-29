package inventory

import "time"

// ListInventoryInput represents input for listing inventory
type ListInventoryInput struct {
	OutletID    string
	WarehouseID string
	ProductID   string
	CategoryID  string
	Search      string
	LowStock    bool
	OutOfStock  bool
	Page        int
	PerPage     int
	SortBy      string
	SortOrder   string
}

// InventorySummary represents inventory summary data
type InventorySummary struct {
	TotalProducts   int     `json:"total_products"`
	TotalValue      float64 `json:"total_value"`
	LowStockCount   int     `json:"low_stock_count"`
	OutOfStockCount int     `json:"out_of_stock_count"`
	ReorderCount    int     `json:"reorder_count"`
}

// AdjustInventoryInput represents input for stock adjustment
type AdjustInventoryInput struct {
	OutletID    string  `json:"outlet_id" validate:"required,min=1"`
	WarehouseID *string `json:"warehouse_id"`
	ProductID   string  `json:"product_id" validate:"required,min=1"`
	VariantID   *string `json:"variant_id"`
	AdjustQty   float64 `json:"adjust_qty" validate:"required"`
	Reason      string  `json:"reason" validate:"required,min=5"`
	UserID      string  `json:"-"`
}

// TransferItemInput represents a transfer item
type TransferItemInput struct {
	ProductID string  `json:"product_id" validate:"required,min=1"`
	VariantID *string `json:"variant_id"`
	Qty       float64 `json:"qty" validate:"required,gt=0"`
	Notes     string  `json:"notes"`
}

// TransferStockInput represents input for stock transfer
type TransferStockInput struct {
	FromOutletID    string              `json:"from_outlet_id" validate:"required,min=1"`
	ToOutletID      string              `json:"to_outlet_id" validate:"required,min=1"`
	FromWarehouseID *string             `json:"from_warehouse_id"`
	ToWarehouseID   *string             `json:"to_warehouse_id"`
	TransferDate    time.Time           `json:"transfer_date"`
	Reason          string              `json:"reason"`
	Items           []TransferItemInput `json:"items" validate:"required,min=1,dive"`
	UserID          string              `json:"-"`
}

// StockCountItemInput represents a stock count item
type StockCountItemInput struct {
	ProductID  string  `json:"product_id" validate:"required,min=1"`
	VariantID  *string `json:"variant_id"`
	SystemQty  float64 `json:"system_qty"`
	CountedQty float64 `json:"counted_qty" validate:"required,min=0"`
	Notes      string  `json:"notes"`
}

// StockCountInput represents input for stock counting
type StockCountInput struct {
	OutletID    string                `json:"outlet_id" validate:"required,min=1"`
	WarehouseID *string               `json:"warehouse_id"`
	CountDate   time.Time             `json:"count_date"`
	Notes       string                `json:"notes"`
	Items       []StockCountItemInput `json:"items" validate:"required,min=1,dive"`
	UserID      string                `json:"-"`
}

// ListMovementsInput represents input for listing stock movements
type ListMovementsInput struct {
	OutletID      string
	WarehouseID   string
	ProductID     string
	MovementType  string
	ReferenceType string
	Page          int
	PerPage       int
	SortBy        string
	SortOrder     string
}
