package response

import "time"

// InventoryResponse for single inventory detail
type InventoryResponse struct {
	ID            string       `json:"id"`
	OutletID      string       `json:"outlet_id"`
	OutletName    string       `json:"outlet_name"`
	WarehouseID   *string      `json:"warehouse_id,omitempty"`
	WarehouseName string       `json:"warehouse_name,omitempty"`
	Product       ProductBrief `json:"product"`
	VariantID     *string      `json:"variant_id,omitempty"`
	VariantName   string       `json:"variant_name,omitempty"`
	QtyOnHand     float64      `json:"qty_on_hand"`
	QtyReserved   float64      `json:"qty_reserved"`
	QtyAvailable  float64      `json:"qty_available"`
	ReorderLevel  float64      `json:"reorder_level"`
	ReorderQty    float64      `json:"reorder_qty"`
	NeedsReorder  bool         `json:"needs_reorder"`
	LastCountAt   *time.Time   `json:"last_count_at,omitempty"`
	UpdatedAt     *time.Time   `json:"updated_at,omitempty"`
}

// InventoryListItem for inventory list
type InventoryListItem struct {
	ID            string     `json:"id"`
	OutletName    string     `json:"outlet_name"`
	WarehouseName string     `json:"warehouse_name,omitempty"`
	ProductSKU    string     `json:"product_sku"`
	ProductName   string     `json:"product_name"`
	VariantName   string     `json:"variant_name,omitempty"`
	Unit          string     `json:"unit"`
	QtyOnHand     float64    `json:"qty_on_hand"`
	QtyAvailable  float64    `json:"qty_available"`
	ReorderLevel  float64    `json:"reorder_level"`
	NeedsReorder  bool       `json:"needs_reorder"`
	LastCountAt   *time.Time `json:"last_count_at,omitempty"`
}

// StockMovementResponse for single stock movement detail
type StockMovementResponse struct {
	ID            string       `json:"id"`
	OutletName    string       `json:"outlet_name"`
	WarehouseName string       `json:"warehouse_name,omitempty"`
	Product       ProductBrief `json:"product"`
	VariantID     *string      `json:"variant_id,omitempty"`
	VariantName   string       `json:"variant_name,omitempty"`
	MovementType  string       `json:"movement_type"`
	Qty           float64      `json:"qty"`
	QtyBefore     float64      `json:"qty_before"`
	QtyAfter      float64      `json:"qty_after"`
	UnitCost      float64      `json:"unit_cost"`
	ReferenceType string       `json:"reference_type"`
	ReferenceID   string       `json:"reference_id"`
	ReferenceNo   string       `json:"reference_no,omitempty"`
	Notes         string       `json:"notes,omitempty"`
	CreatedBy     UserBrief    `json:"created_by"`
	CreatedAt     time.Time    `json:"created_at"`
}

// StockMovementListItem for stock movement list
type StockMovementListItem struct {
	ID            string    `json:"id"`
	OutletName    string    `json:"outlet_name"`
	ProductSKU    string    `json:"product_sku"`
	ProductName   string    `json:"product_name"`
	MovementType  string    `json:"movement_type"`
	Qty           float64   `json:"qty"`
	QtyBefore     float64   `json:"qty_before"`
	QtyAfter      float64   `json:"qty_after"`
	ReferenceType string    `json:"reference_type"`
	ReferenceNo   string    `json:"reference_no,omitempty"`
	CreatedByName string    `json:"created_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}

// InventorySummary for inventory dashboard/summary
type InventorySummary struct {
	TotalProducts   int     `json:"total_products"`
	TotalValue      float64 `json:"total_value"`
	LowStockCount   int     `json:"low_stock_count"`
	OutOfStockCount int     `json:"out_of_stock_count"`
	ReorderCount    int     `json:"reorder_count"`
}

// LowStockAlert for low stock notification
type LowStockAlert struct {
	ProductID    string  `json:"product_id"`
	ProductSKU   string  `json:"product_sku"`
	ProductName  string  `json:"product_name"`
	OutletName   string  `json:"outlet_name"`
	QtyAvailable float64 `json:"qty_available"`
	ReorderLevel float64 `json:"reorder_level"`
	ReorderQty   float64 `json:"reorder_qty"`
}
