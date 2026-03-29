package request

// GoodsReceiptItemInput for GR item
type GoodsReceiptItemInput struct {
	POItemID     string  `json:"po_item_id" binding:"required,min=1"`
	ProductID    string  `json:"product_id" binding:"required,min=1"`
	VariantID    *string `json:"variant_id" binding:"omitempty,min=1"`
	LocationID   *string `json:"location_id" binding:"omitempty,min=1"`
	QtyReceived  float64 `json:"qty_received" binding:"required,min=0"`
	QtyRejected  float64 `json:"qty_rejected" binding:"omitempty,min=0"`
	RejectReason string  `json:"reject_reason" binding:"omitempty,max=200"`
	BatchNo      string  `json:"batch_no" binding:"omitempty,max=50"`
	ExpiryDate   string  `json:"expiry_date" binding:"omitempty,datetime=2006-01-02"`
}

// CreateGoodsReceiptRequest for creating goods receipt
type CreateGoodsReceiptRequest struct {
	PurchaseOrderID string                  `json:"purchase_order_id" binding:"required,min=1"`
	WarehouseID     string                  `json:"warehouse_id" binding:"required,min=1"`
	ReceiptDate     string                  `json:"receipt_date" binding:"required,datetime=2006-01-02"`
	Notes           string                  `json:"notes" binding:"omitempty,max=1000"`
	Items           []GoodsReceiptItemInput `json:"items" binding:"required,min=1,dive"`
}

// UpdateGoodsReceiptRequest for updating goods receipt (draft only)
type UpdateGoodsReceiptRequest struct {
	ReceiptDate string                  `json:"receipt_date" binding:"omitempty,datetime=2006-01-02"`
	Notes       string                  `json:"notes" binding:"omitempty,max=1000"`
	Items       []GoodsReceiptItemInput `json:"items" binding:"omitempty,min=1,dive"`
}

// CompleteGoodsReceiptRequest for completing goods receipt
type CompleteGoodsReceiptRequest struct {
	Notes string `json:"notes" binding:"omitempty,max=500"`
}

// ListGoodsReceiptsRequest for listing goods receipts
type ListGoodsReceiptsRequest struct {
	Pagination
	Sort
	DateRange
	PurchaseOrderID string `form:"purchase_order_id" json:"purchase_order_id"`
	WarehouseID     string `form:"warehouse_id" json:"warehouse_id"`
	Status          string `form:"status" json:"status" binding:"omitempty,oneof=draft completed canceled"`
	Search          string `form:"search" json:"search"`
}
