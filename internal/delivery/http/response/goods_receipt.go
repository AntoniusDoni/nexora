package response

import "time"

// GoodsReceiptResponse for single GR detail
type GoodsReceiptResponse struct {
	ID            string                     `json:"id"`
	ReceiptNo     string                     `json:"receipt_no"`
	PurchaseOrder PurchaseOrderBrief         `json:"purchase_order"`
	WarehouseID   string                     `json:"warehouse_id"`
	WarehouseName string                     `json:"warehouse_name"`
	Status        string                     `json:"status"`
	ReceiptDate   time.Time                  `json:"receipt_date"`
	Notes         string                     `json:"notes,omitempty"`
	Receiver      UserBrief                  `json:"receiver"`
	Items         []GoodsReceiptItemResponse `json:"items"`
	CreatedAt     time.Time                  `json:"created_at"`
	UpdatedAt     *time.Time                 `json:"updated_at,omitempty"`
}

// GoodsReceiptListItem for GR list
type GoodsReceiptListItem struct {
	ID            string    `json:"id"`
	ReceiptNo     string    `json:"receipt_no"`
	PONo          string    `json:"po_no"`
	WarehouseName string    `json:"warehouse_name"`
	Status        string    `json:"status"`
	ReceiptDate   time.Time `json:"receipt_date"`
	ItemCount     int       `json:"item_count"`
	TotalReceived int       `json:"total_received"`
	TotalRejected int       `json:"total_rejected"`
	ReceiverName  string    `json:"receiver_name"`
	CreatedAt     time.Time `json:"created_at"`
}

// GoodsReceiptItemResponse for GR item detail
type GoodsReceiptItemResponse struct {
	ID           string       `json:"id"`
	POItemID     string       `json:"po_item_id"`
	Product      ProductBrief `json:"product"`
	VariantID    *string      `json:"variant_id,omitempty"`
	VariantName  string       `json:"variant_name,omitempty"`
	LocationID   *string      `json:"location_id,omitempty"`
	LocationName string       `json:"location_name,omitempty"`
	QtyOrdered   float64      `json:"qty_ordered"`
	QtyReceived  float64      `json:"qty_received"`
	QtyRejected  float64      `json:"qty_rejected"`
	RejectReason string       `json:"reject_reason,omitempty"`
	BatchNo      string       `json:"batch_no,omitempty"`
	ExpiryDate   *time.Time   `json:"expiry_date,omitempty"`
}
