package request

// CreateSupplierRequest for creating a new supplier
type CreateSupplierRequest struct {
	Code          string  `json:"code" binding:"required,min=1,max=50"`
	Name          string  `json:"name" binding:"required,min=2,max=100"`
	Phone         string  `json:"phone" binding:"omitempty,min=10,max=20"`
	Email         string  `json:"email" binding:"omitempty,email"`
	Address       string  `json:"address" binding:"omitempty,max=500"`
	ContactPerson string  `json:"contact_person" binding:"omitempty,max=100"`
	PaymentTerms  string  `json:"payment_terms" binding:"omitempty,max=50"`
	PaymentDays   int     `json:"payment_days" binding:"omitempty,min=0,max=365"`
	CreditLimit   float64 `json:"credit_limit" binding:"omitempty,min=0"`
	IsActive      *bool   `json:"is_active"`
}

// UpdateSupplierRequest for updating a supplier
type UpdateSupplierRequest struct {
	Code          string   `json:"code" binding:"omitempty,min=1,max=50"`
	Name          string   `json:"name" binding:"omitempty,min=2,max=100"`
	Phone         string   `json:"phone" binding:"omitempty,min=10,max=20"`
	Email         string   `json:"email" binding:"omitempty,email"`
	Address       string   `json:"address" binding:"omitempty,max=500"`
	ContactPerson string   `json:"contact_person" binding:"omitempty,max=100"`
	PaymentTerms  string   `json:"payment_terms" binding:"omitempty,max=50"`
	PaymentDays   *int     `json:"payment_days" binding:"omitempty,min=0,max=365"`
	CreditLimit   *float64 `json:"credit_limit" binding:"omitempty,min=0"`
	IsActive      *bool    `json:"is_active"`
}

// ListSuppliersRequest for listing suppliers with filters
type ListSuppliersRequest struct {
	Pagination
	Sort
	Search   string `form:"search" json:"search"`
	IsActive *bool  `form:"is_active" json:"is_active"`
}

// PurchaseRequestItemInput for PR item
type PurchaseRequestItemInput struct {
	ProductID     string  `json:"product_id" binding:"required,min=1"`
	VariantID     *string `json:"variant_id" binding:"omitempty,min=1"`
	QtyRequested  float64 `json:"qty_requested" binding:"required,gt=0"`
	EstimatedCost float64 `json:"estimated_cost" binding:"required,min=0"`
	Notes         string  `json:"notes" binding:"omitempty,max=500"`
}

// CreatePurchaseRequestRequest for creating a new purchase request
type CreatePurchaseRequestRequest struct {
	OutletID     string                     `json:"outlet_id" binding:"required,min=1"`
	Priority     string                     `json:"priority" binding:"required,oneof=low normal high urgent"`
	RequiredDate string                     `json:"required_date" binding:"omitempty,datetime=2006-01-02"`
	Reason       string                     `json:"reason" binding:"omitempty,max=500"`
	Notes        string                     `json:"notes" binding:"omitempty,max=1000"`
	Items        []PurchaseRequestItemInput `json:"items" binding:"required,min=1,dive"`
}

// UpdatePurchaseRequestRequest for updating a purchase request
type UpdatePurchaseRequestRequest struct {
	Priority     string                     `json:"priority" binding:"omitempty,oneof=low normal high urgent"`
	RequiredDate string                     `json:"required_date" binding:"omitempty,datetime=2006-01-02"`
	Reason       string                     `json:"reason" binding:"omitempty,max=500"`
	Notes        string                     `json:"notes" binding:"omitempty,max=1000"`
	Items        []PurchaseRequestItemInput `json:"items" binding:"omitempty,min=1,dive"`
}

// ApprovePurchaseRequestRequest for approving a purchase request
type ApprovePurchaseRequestRequest struct {
	Notes string `json:"notes" binding:"omitempty,max=500"`
}

// RejectPurchaseRequestRequest for rejecting a purchase request
type RejectPurchaseRequestRequest struct {
	Reason string `json:"reason" binding:"required,min=10,max=500"`
}

// ListPurchaseRequestsRequest for listing purchase requests
type ListPurchaseRequestsRequest struct {
	Pagination
	Sort
	DateRange
	OutletID string `form:"outlet_id" json:"outlet_id"`
	Status   string `form:"status" json:"status" binding:"omitempty,oneof=draft pending approved rejected converted canceled"`
	Priority string `form:"priority" json:"priority" binding:"omitempty,oneof=low normal high urgent"`
	Search   string `form:"search" json:"search"`
}
