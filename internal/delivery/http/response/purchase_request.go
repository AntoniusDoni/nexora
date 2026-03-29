package response

import "time"

// SupplierResponse for single supplier detail
type SupplierResponse struct {
	ID            string     `json:"id"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	Phone         string     `json:"phone,omitempty"`
	Email         string     `json:"email,omitempty"`
	Address       string     `json:"address,omitempty"`
	ContactPerson string     `json:"contact_person,omitempty"`
	PaymentTerms  string     `json:"payment_terms,omitempty"`
	PaymentDays   int        `json:"payment_days"`
	CreditLimit   float64    `json:"credit_limit"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
}

// SupplierListItem for supplier list
type SupplierListItem struct {
	ID            string    `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Phone         string    `json:"phone,omitempty"`
	Email         string    `json:"email,omitempty"`
	ContactPerson string    `json:"contact_person,omitempty"`
	IsActive      bool      `json:"is_active"`
	TotalOrders   int       `json:"total_orders"`
	CreatedAt     time.Time `json:"created_at"`
}

// SupplierBrief for brief supplier info
type SupplierBrief struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// PurchaseRequestResponse for single PR detail
type PurchaseRequestResponse struct {
	ID             string                        `json:"id"`
	PRNo           string                        `json:"pr_no"`
	OutletID       string                        `json:"outlet_id"`
	OutletName     string                        `json:"outlet_name"`
	Status         string                        `json:"status"`
	Priority       string                        `json:"priority"`
	RequestDate    time.Time                     `json:"request_date"`
	RequiredDate   *time.Time                    `json:"required_date,omitempty"`
	Reason         string                        `json:"reason,omitempty"`
	Notes          string                        `json:"notes,omitempty"`
	TotalEstimate  float64                       `json:"total_estimate"`
	Requester      UserBrief                     `json:"requester"`
	Approver       *UserBrief                    `json:"approver,omitempty"`
	ApprovedAt     *time.Time                    `json:"approved_at,omitempty"`
	Rejecter       *UserBrief                    `json:"rejecter,omitempty"`
	RejectedAt     *time.Time                    `json:"rejected_at,omitempty"`
	RejectionNotes string                        `json:"rejection_notes,omitempty"`
	Items          []PurchaseRequestItemResponse `json:"items"`
	CreatedAt      time.Time                     `json:"created_at"`
	UpdatedAt      *time.Time                    `json:"updated_at,omitempty"`
}

// PurchaseRequestListItem for PR list
type PurchaseRequestListItem struct {
	ID            string     `json:"id"`
	PRNo          string     `json:"pr_no"`
	OutletName    string     `json:"outlet_name"`
	Status        string     `json:"status"`
	Priority      string     `json:"priority"`
	RequestDate   time.Time  `json:"request_date"`
	RequiredDate  *time.Time `json:"required_date,omitempty"`
	TotalEstimate float64    `json:"total_estimate"`
	RequesterName string     `json:"requester_name"`
	ItemCount     int        `json:"item_count"`
	CreatedAt     time.Time  `json:"created_at"`
}

// PurchaseRequestItemResponse for PR item detail
type PurchaseRequestItemResponse struct {
	ID            string       `json:"id"`
	Product       ProductBrief `json:"product"`
	VariantID     *string      `json:"variant_id,omitempty"`
	VariantName   string       `json:"variant_name,omitempty"`
	QtyRequested  float64      `json:"qty_requested"`
	EstimatedCost float64      `json:"estimated_cost"`
	LineTotal     float64      `json:"line_total"`
	Notes         string       `json:"notes,omitempty"`
}
