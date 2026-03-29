package request

// ListInventoryRequest for listing inventory with filters
type ListInventoryRequest struct {
	Pagination
	Sort
	OutletID    string `form:"outlet_id" json:"outlet_id"`
	WarehouseID string `form:"warehouse_id" json:"warehouse_id"`
	ProductID   string `form:"product_id" json:"product_id"`
	CategoryID  string `form:"category_id" json:"category_id"`
	Search      string `form:"search" json:"search"`
	LowStock    bool   `form:"low_stock" json:"low_stock"`
	OutOfStock  bool   `form:"out_of_stock" json:"out_of_stock"`
}

// AdjustInventoryRequest for stock adjustment
type AdjustInventoryRequest struct {
	OutletID    string  `json:"outlet_id" binding:"required,min=1"`
	WarehouseID *string `json:"warehouse_id" binding:"omitempty,min=1"`
	ProductID   string  `json:"product_id" binding:"required,min=1"`
	VariantID   *string `json:"variant_id" binding:"omitempty,min=1"`
	AdjustQty   float64 `json:"adjust_qty" binding:"required"`
	Reason      string  `json:"reason" binding:"required,min=5,max=500"`
}

// TransferStockRequest for stock transfer between locations
type TransferStockRequest struct {
	FromOutletID    string                   `json:"from_outlet_id" binding:"required,min=1"`
	ToOutletID      string                   `json:"to_outlet_id" binding:"required,min=1"`
	FromWarehouseID *string                  `json:"from_warehouse_id" binding:"omitempty,min=1"`
	ToWarehouseID   *string                  `json:"to_warehouse_id" binding:"omitempty,min=1"`
	TransferDate    string                   `json:"transfer_date" binding:"required,datetime=2006-01-02"`
	Reason          string                   `json:"reason" binding:"omitempty,max=200"`
	Items           []TransferStockItemInput `json:"items" binding:"required,min=1,dive"`
}

// TransferStockItemInput for transfer item
type TransferStockItemInput struct {
	ProductID string  `json:"product_id" binding:"required,min=1"`
	VariantID *string `json:"variant_id" binding:"omitempty,min=1"`
	Qty       float64 `json:"qty" binding:"required,gt=0"`
	Notes     string  `json:"notes" binding:"omitempty,max=200"`
}

// ListStockMovementsRequest for listing stock movements
type ListStockMovementsRequest struct {
	Pagination
	Sort
	DateRange
	OutletID      string `form:"outlet_id" json:"outlet_id"`
	WarehouseID   string `form:"warehouse_id" json:"warehouse_id"`
	ProductID     string `form:"product_id" json:"product_id"`
	MovementType  string `form:"movement_type" json:"movement_type" binding:"omitempty,oneof=in out adjustment transfer reserve release"`
	ReferenceType string `form:"reference_type" json:"reference_type"`
}

// StockCountRequest for stock counting/reconciliation
type StockCountRequest struct {
	OutletID    string                `json:"outlet_id" binding:"required,min=1"`
	WarehouseID *string               `json:"warehouse_id" binding:"omitempty,min=1"`
	CountDate   string                `json:"count_date" binding:"required,datetime=2006-01-02"`
	Notes       string                `json:"notes" binding:"omitempty,max=500"`
	Items       []StockCountItemInput `json:"items" binding:"required,min=1,dive"`
}

// StockCountItemInput for stock count item
type StockCountItemInput struct {
	ProductID  string  `json:"product_id" binding:"required,min=1"`
	VariantID  *string `json:"variant_id" binding:"omitempty,min=1"`
	SystemQty  float64 `json:"system_qty"`
	CountedQty float64 `json:"counted_qty" binding:"required,min=0"`
	Notes      string  `json:"notes" binding:"omitempty,max=200"`
}
