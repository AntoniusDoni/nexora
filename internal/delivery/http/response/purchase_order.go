package response

import "time"

// PurchaseOrderResponse for single PO detail
type PurchaseOrderResponse struct {
	ID            string                      `json:"id"`
	PONo          string                      `json:"po_no"`
	Supplier      SupplierBrief               `json:"supplier"`
	OutletID      string                      `json:"outlet_id"`
	OutletName    string                      `json:"outlet_name"`
	WarehouseID   string                      `json:"warehouse_id"`
	WarehouseName string                      `json:"warehouse_name"`
	PReferenceID  *string                     `json:"pr_reference_id,omitempty"`
	PReferenceNo  string                      `json:"pr_reference_no,omitempty"`
	Status        string                      `json:"status"`
	OrderDate     time.Time                   `json:"order_date"`
	ExpectedDate  *time.Time                  `json:"expected_date,omitempty"`
	Subtotal      float64                     `json:"subtotal"`
	TaxTotal      float64                     `json:"tax_total"`
	DiscountTotal float64                     `json:"discount_total"`
	ShippingCost  float64                     `json:"shipping_cost"`
	TotalAmount   float64                     `json:"total_amount"`
	Notes         string                      `json:"notes,omitempty"`
	PaymentTerms  string                      `json:"payment_terms,omitempty"`
	Creator       UserBrief                   `json:"creator"`
	Approver      *UserBrief                  `json:"approver,omitempty"`
	ApprovedAt    *time.Time                  `json:"approved_at,omitempty"`
	ReceivedAt    *time.Time                  `json:"received_at,omitempty"`
	Receiver      *UserBrief                  `json:"receiver,omitempty"`
	Items         []PurchaseOrderItemResponse `json:"items"`
	GoodsReceipts []GoodsReceiptBrief         `json:"goods_receipts,omitempty"`
	CreatedAt     time.Time                   `json:"created_at"`
	UpdatedAt     *time.Time                  `json:"updated_at,omitempty"`
}

// PurchaseOrderListItem for PO list
type PurchaseOrderListItem struct {
	ID            string     `json:"id"`
	PONo          string     `json:"po_no"`
	SupplierName  string     `json:"supplier_name"`
	OutletName    string     `json:"outlet_name"`
	Status        string     `json:"status"`
	OrderDate     time.Time  `json:"order_date"`
	ExpectedDate  *time.Time `json:"expected_date,omitempty"`
	TotalAmount   float64    `json:"total_amount"`
	ItemCount     int        `json:"item_count"`
	ReceivedCount int        `json:"received_count"`
	CreatorName   string     `json:"creator_name"`
	CreatedAt     time.Time  `json:"created_at"`
}

// PurchaseOrderItemResponse for PO item detail
type PurchaseOrderItemResponse struct {
	ID             string       `json:"id"`
	Product        ProductBrief `json:"product"`
	VariantID      *string      `json:"variant_id,omitempty"`
	VariantName    string       `json:"variant_name,omitempty"`
	QtyOrdered     float64      `json:"qty_ordered"`
	QtyReceived    float64      `json:"qty_received"`
	QtyPending     float64      `json:"qty_pending"`
	UnitCost       float64      `json:"unit_cost"`
	TaxAmount      float64      `json:"tax_amount"`
	DiscountAmount float64      `json:"discount_amount"`
	LineTotal      float64      `json:"line_total"`
}

// GoodsReceiptBrief for brief GR info in PO
type GoodsReceiptBrief struct {
	ID          string    `json:"id"`
	ReceiptNo   string    `json:"receipt_no"`
	ReceiptDate time.Time `json:"receipt_date"`
	Status      string    `json:"status"`
	ItemCount   int       `json:"item_count"`
}

// PurchaseOrderBrief for brief PO info
type PurchaseOrderBrief struct {
	ID          string  `json:"id"`
	PONo        string  `json:"po_no"`
	Status      string  `json:"status"`
	TotalAmount float64 `json:"total_amount"`
}
