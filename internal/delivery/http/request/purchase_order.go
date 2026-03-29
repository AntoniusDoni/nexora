package request

// PurchaseOrderItemInput for PO item
type PurchaseOrderItemInput struct {
	ProductID      string  `json:"product_id" binding:"required,min=1"`
	VariantID      *string `json:"variant_id" binding:"omitempty,min=1"`
	TaxConfigID    *string `json:"tax_config_id" binding:"omitempty,min=1"`
	QtyOrdered     float64 `json:"qty_ordered" binding:"required,gt=0"`
	UnitCost       float64 `json:"unit_cost" binding:"required,min=0"`
	DiscountAmount float64 `json:"discount_amount" binding:"omitempty,min=0"`
}

// CreatePurchaseOrderRequest for creating a new purchase order
type CreatePurchaseOrderRequest struct {
	SupplierID    string                   `json:"supplier_id" binding:"required,min=1"`
	OutletID      string                   `json:"outlet_id" binding:"required,min=1"`
	WarehouseID   string                   `json:"warehouse_id" binding:"required,min=1"`
	PReferenceID  *string                  `json:"pr_reference_id" binding:"omitempty,min=1"`
	ExpectedDate  string                   `json:"expected_date" binding:"omitempty,datetime=2006-01-02"`
	PaymentTerms  string                   `json:"payment_terms" binding:"omitempty,max=50"`
	ShippingCost  float64                  `json:"shipping_cost" binding:"omitempty,min=0"`
	DiscountTotal float64                  `json:"discount_total" binding:"omitempty,min=0"`
	Notes         string                   `json:"notes" binding:"omitempty,max=1000"`
	Items         []PurchaseOrderItemInput `json:"items" binding:"required,min=1,dive"`
}

// UpdatePurchaseOrderRequest for updating a purchase order
type UpdatePurchaseOrderRequest struct {
	ExpectedDate  string                   `json:"expected_date" binding:"omitempty,datetime=2006-01-02"`
	PaymentTerms  string                   `json:"payment_terms" binding:"omitempty,max=50"`
	ShippingCost  *float64                 `json:"shipping_cost" binding:"omitempty,min=0"`
	DiscountTotal *float64                 `json:"discount_total" binding:"omitempty,min=0"`
	Notes         string                   `json:"notes" binding:"omitempty,max=1000"`
	Items         []PurchaseOrderItemInput `json:"items" binding:"omitempty,min=1,dive"`
}

// ApprovePurchaseOrderRequest for approving a purchase order
type ApprovePurchaseOrderRequest struct {
	Notes string `json:"notes" binding:"omitempty,max=500"`
}

// SendPurchaseOrderRequest for marking PO as sent to supplier
type SendPurchaseOrderRequest struct {
	SentDate string `json:"sent_date" binding:"omitempty,datetime=2006-01-02"`
	Notes    string `json:"notes" binding:"omitempty,max=500"`
}

// ListPurchaseOrdersRequest for listing purchase orders
type ListPurchaseOrdersRequest struct {
	Pagination
	Sort
	DateRange
	SupplierID  string `form:"supplier_id" json:"supplier_id"`
	OutletID    string `form:"outlet_id" json:"outlet_id"`
	WarehouseID string `form:"warehouse_id" json:"warehouse_id"`
	Status      string `form:"status" json:"status" binding:"omitempty,oneof=draft pending approved sent partial_received received canceled closed"`
	Search      string `form:"search" json:"search"`
}

// ConvertPRtoPORequest for converting PR to PO
type ConvertPRtoPORequest struct {
	SupplierID   string  `json:"supplier_id" binding:"required,min=1"`
	WarehouseID  string  `json:"warehouse_id" binding:"required,min=1"`
	ExpectedDate string  `json:"expected_date" binding:"omitempty,datetime=2006-01-02"`
	PaymentTerms string  `json:"payment_terms" binding:"omitempty,max=50"`
	ShippingCost float64 `json:"shipping_cost" binding:"omitempty,min=0"`
	Notes        string  `json:"notes" binding:"omitempty,max=1000"`
}
