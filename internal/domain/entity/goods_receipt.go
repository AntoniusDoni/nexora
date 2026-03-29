package entity

import "time"

// GoodsReceiptStatus represents the status of goods receipt
type GoodsReceiptStatus string

const (
	GRStatusDraft     GoodsReceiptStatus = "draft"
	GRStatusCompleted GoodsReceiptStatus = "completed"
	GRStatusCanceled  GoodsReceiptStatus = "canceled"
)

// GoodsReceipt represents receiving goods from a purchase order
type GoodsReceipt struct {
	IDField
	PurchaseOrderID string             `json:"purchase_order_id" gorm:"type:uuid;not null;index"`
	WarehouseID     *string            `json:"warehouse_id,omitempty" gorm:"type:uuid"`
	ReceivedBy      string             `json:"received_by" gorm:"type:uuid;not null"`
	ReceiptNo       string             `json:"receipt_no" gorm:"size:50;uniqueIndex;not null"`
	ReceiptDate     time.Time          `json:"receipt_date" gorm:"not null"`
	Status          GoodsReceiptStatus `json:"status" gorm:"size:20;default:'draft'"`
	Notes           string             `json:"notes,omitempty" gorm:"type:text"`
	TimestampFields
	AuditFields

	// Relations
	Items         []GoodsReceiptItem `json:"items,omitempty" gorm:"foreignKey:GoodsReceiptID"`
	PurchaseOrder *PurchaseOrder     `json:"purchase_order,omitempty" gorm:"foreignKey:PurchaseOrderID"`
}

// GoodsReceiptItem represents an item in goods receipt
type GoodsReceiptItem struct {
	IDField
	GoodsReceiptID string     `json:"goods_receipt_id" gorm:"type:uuid;not null;index"`
	POItemID       string     `json:"po_item_id" gorm:"type:uuid;not null"`
	ProductID      string     `json:"product_id" gorm:"type:uuid;not null;index"`
	VariantID      *string    `json:"variant_id,omitempty" gorm:"type:uuid"`
	LocationID     *string    `json:"location_id,omitempty" gorm:"type:uuid"`
	QtyReceived    float64    `json:"qty_received" gorm:"type:decimal(15,4);not null"`
	QtyRejected    float64    `json:"qty_rejected" gorm:"type:decimal(15,4);default:0"`
	RejectReason   string     `json:"reject_reason,omitempty" gorm:"type:text"`
	BatchNo        string     `json:"batch_no,omitempty" gorm:"size:50"`
	ExpiryDate     *time.Time `json:"expiry_date,omitempty"`
	TimestampFields

	// Relations
	Product *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Variant *ProductVariant `json:"variant,omitempty" gorm:"foreignKey:VariantID"`
}

// CanComplete checks if a GR can be completed
func (gr *GoodsReceipt) CanComplete() bool {
	return gr.Status == GRStatusDraft
}

// CanEdit checks if a GR can be edited
func (gr *GoodsReceipt) CanEdit() bool {
	return gr.Status == GRStatusDraft
}

// CanCancel checks if a GR can be canceled
func (gr *GoodsReceipt) CanCancel() bool {
	return gr.Status == GRStatusDraft
}

// GetTotalReceived returns total received quantity
func (gr *GoodsReceipt) GetTotalReceived() float64 {
	var total float64
	for _, item := range gr.Items {
		total += item.QtyReceived
	}
	return total
}

// GetTotalRejected returns total rejected quantity
func (gr *GoodsReceipt) GetTotalRejected() float64 {
	var total float64
	for _, item := range gr.Items {
		total += item.QtyRejected
	}
	return total
}
