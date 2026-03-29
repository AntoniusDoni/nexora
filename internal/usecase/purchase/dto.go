package purchase

import "time"

// CreateSupplierInput represents input for creating a supplier
type CreateSupplierInput struct {
	Code          string  `json:"code" validate:"required,min=1,max=50"`
	Name          string  `json:"name" validate:"required,min=2,max=100"`
	Phone         string  `json:"phone"`
	Email         string  `json:"email" validate:"omitempty,email"`
	Address       string  `json:"address"`
	ContactPerson string  `json:"contact_person"`
	PaymentTerms  string  `json:"payment_terms"`
	PaymentDays   int     `json:"payment_days"`
	CreditLimit   float64 `json:"credit_limit"`
}

// UpdateSupplierInput represents input for updating a supplier
type UpdateSupplierInput struct {
	Name          string   `json:"name"`
	Phone         string   `json:"phone"`
	Email         string   `json:"email"`
	Address       string   `json:"address"`
	ContactPerson string   `json:"contact_person"`
	PaymentTerms  string   `json:"payment_terms"`
	PaymentDays   *int     `json:"payment_days"`
	CreditLimit   *float64 `json:"credit_limit"`
	IsActive      *bool    `json:"is_active"`
}

// ListSupplierInput represents input for listing suppliers
type ListSupplierInput struct {
	Search    string
	IsActive  *bool
	Page      int
	PerPage   int
	SortBy    string
	SortOrder string
}

// PRItemInput represents a PR item input
type PRItemInput struct {
	ProductID     string  `json:"product_id" validate:"required"`
	VariantID     *string `json:"variant_id"`
	QtyRequested  float64 `json:"qty_requested" validate:"required,gt=0"`
	EstimatedCost float64 `json:"estimated_cost" validate:"required,min=0"`
	Notes         string  `json:"notes"`
}

// CreatePRInput represents input for creating a purchase request
type CreatePRInput struct {
	OutletID     string        `json:"outlet_id" validate:"required"`
	RequestedBy  string        `json:"-"`
	Priority     string        `json:"priority" validate:"required,oneof=low normal high urgent"`
	RequiredDate *time.Time    `json:"required_date"`
	Reason       string        `json:"reason"`
	Notes        string        `json:"notes"`
	Items        []PRItemInput `json:"items" validate:"required,min=1,dive"`
}

// UpdatePRInput represents input for updating a purchase request
type UpdatePRInput struct {
	Priority     string        `json:"priority"`
	RequiredDate *time.Time    `json:"required_date"`
	Reason       string        `json:"reason"`
	Notes        string        `json:"notes"`
	Items        []PRItemInput `json:"items"`
}

// ListPRInput represents input for listing purchase requests
type ListPRInput struct {
	OutletID  string
	Status    string
	Priority  string
	Search    string
	Page      int
	PerPage   int
	SortBy    string
	SortOrder string
}

// ConvertPRtoPOInput represents input for converting PR to PO
type ConvertPRtoPOInput struct {
	SupplierID   string     `json:"supplier_id" validate:"required"`
	WarehouseID  string     `json:"warehouse_id"`
	ExpectedDate *time.Time `json:"expected_date"`
	PaymentTerms string     `json:"payment_terms"`
	ShippingCost float64    `json:"shipping_cost"`
	Notes        string     `json:"notes"`
	CreatedBy    string     `json:"-"`
}

// POItemInput represents a PO item input
type POItemInput struct {
	ProductID      string  `json:"product_id" validate:"required"`
	VariantID      *string `json:"variant_id"`
	QtyOrdered     float64 `json:"qty_ordered" validate:"required,gt=0"`
	UnitCost       float64 `json:"unit_cost" validate:"required,min=0"`
	DiscountAmount float64 `json:"discount_amount"`
}

// CreatePOInput represents input for creating a purchase order
type CreatePOInput struct {
	SupplierID    string        `json:"supplier_id" validate:"required"`
	OutletID      string        `json:"outlet_id" validate:"required"`
	WarehouseID   string        `json:"warehouse_id"`
	PReferenceID  *string       `json:"pr_reference_id"`
	ExpectedDate  *time.Time    `json:"expected_date"`
	PaymentTerms  string        `json:"payment_terms"`
	ShippingCost  float64       `json:"shipping_cost"`
	DiscountTotal float64       `json:"discount_total"`
	Notes         string        `json:"notes"`
	Items         []POItemInput `json:"items" validate:"required,min=1,dive"`
	CreatedBy     string        `json:"-"`
}

// UpdatePOInput represents input for updating a purchase order
type UpdatePOInput struct {
	ExpectedDate  *time.Time    `json:"expected_date"`
	PaymentTerms  string        `json:"payment_terms"`
	ShippingCost  *float64      `json:"shipping_cost"`
	DiscountTotal *float64      `json:"discount_total"`
	Notes         string        `json:"notes"`
	Items         []POItemInput `json:"items"`
}

// ListPOInput represents input for listing purchase orders
type ListPOInput struct {
	SupplierID  string
	OutletID    string
	WarehouseID string
	Status      string
	Search      string
	Page        int
	PerPage     int
	SortBy      string
	SortOrder   string
}

// GRItemInput represents a GR item input
type GRItemInput struct {
	POItemID     string     `json:"po_item_id" validate:"required"`
	ProductID    string     `json:"product_id" validate:"required"`
	VariantID    *string    `json:"variant_id"`
	LocationID   *string    `json:"location_id"`
	QtyReceived  float64    `json:"qty_received" validate:"required,min=0"`
	QtyRejected  float64    `json:"qty_rejected"`
	RejectReason string     `json:"reject_reason"`
	BatchNo      string     `json:"batch_no"`
	ExpiryDate   *time.Time `json:"expiry_date"`
}

// CreateGRInput represents input for creating a goods receipt
type CreateGRInput struct {
	PurchaseOrderID string        `json:"purchase_order_id" validate:"required"`
	WarehouseID     string        `json:"warehouse_id"`
	ReceiptDate     time.Time     `json:"receipt_date" validate:"required"`
	Notes           string        `json:"notes"`
	Items           []GRItemInput `json:"items" validate:"required,min=1,dive"`
	ReceivedBy      string        `json:"-"`
}

// UpdateGRInput represents input for updating a goods receipt
type UpdateGRInput struct {
	ReceiptDate *time.Time    `json:"receipt_date"`
	Notes       string        `json:"notes"`
	Items       []GRItemInput `json:"items"`
}

// ListGRInput represents input for listing goods receipts
type ListGRInput struct {
	PurchaseOrderID string
	WarehouseID     string
	Status          string
	Search          string
	Page            int
	PerPage         int
	SortBy          string
	SortOrder       string
}
