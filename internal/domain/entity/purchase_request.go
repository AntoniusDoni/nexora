package entity

import "time"

// PurchaseRequestStatus represents the status of a purchase request
type PurchaseRequestStatus string

const (
	PRStatusDraft     PurchaseRequestStatus = "draft"
	PRStatusPending   PurchaseRequestStatus = "pending"
	PRStatusApproved  PurchaseRequestStatus = "approved"
	PRStatusRejected  PurchaseRequestStatus = "rejected"
	PRStatusConverted PurchaseRequestStatus = "converted"
	PRStatusCanceled  PurchaseRequestStatus = "canceled"
)

// PurchaseRequest represents a purchase request (PR) for procurement
type PurchaseRequest struct {
	IDField
	OutletID       string                `json:"outlet_id" gorm:"type:uuid;not null;index"`
	RequestedBy    string                `json:"requested_by" gorm:"type:uuid;not null;index"`
	PRNo           string                `json:"pr_no" gorm:"size:50;uniqueIndex;not null"`
	Status         PurchaseRequestStatus `json:"status" gorm:"size:20;default:'draft'"`
	Priority       string                `json:"priority" gorm:"size:20;default:'normal'"`
	RequestDate    time.Time             `json:"request_date" gorm:"not null"`
	RequiredDate   *time.Time            `json:"required_date,omitempty"`
	Reason         string                `json:"reason,omitempty" gorm:"type:text"`
	Notes          string                `json:"notes,omitempty" gorm:"type:text"`
	TotalEstimate  float64               `json:"total_estimate" gorm:"type:decimal(15,2);default:0"`
	ApprovedBy     *string               `json:"approved_by,omitempty" gorm:"type:uuid"`
	ApprovedAt     *time.Time            `json:"approved_at,omitempty"`
	RejectedBy     *string               `json:"rejected_by,omitempty" gorm:"type:uuid"`
	RejectedAt     *time.Time            `json:"rejected_at,omitempty"`
	RejectionNotes string                `json:"rejection_notes,omitempty" gorm:"type:text"`
	TimestampFields
	AuditFields

	// Relations (loaded manually, not via GORM auto-load)
	Items []PurchaseRequestItem `json:"items,omitempty" gorm:"foreignKey:PurchaseRequestID"`
}

// PurchaseRequestItem represents an item in a purchase request
type PurchaseRequestItem struct {
	IDField
	PurchaseRequestID string  `json:"purchase_request_id" gorm:"type:uuid;not null;index"`
	ProductID         string  `json:"product_id" gorm:"type:uuid;not null;index"`
	VariantID         *string `json:"variant_id,omitempty" gorm:"type:uuid"`
	QtyRequested      float64 `json:"qty_requested" gorm:"type:decimal(15,4);not null"`
	EstimatedCost     float64 `json:"estimated_cost" gorm:"type:decimal(15,2);default:0"`
	LineTotal         float64 `json:"line_total" gorm:"type:decimal(15,2);default:0"`
	Notes             string  `json:"notes,omitempty" gorm:"type:text"`
	TimestampFields

	// Relations
	Product *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Variant *ProductVariant `json:"variant,omitempty" gorm:"foreignKey:VariantID"`
}

// CanApprove checks if a PR can be approved
func (pr *PurchaseRequest) CanApprove() bool {
	return pr.Status == PRStatusPending
}

// CanReject checks if a PR can be rejected
func (pr *PurchaseRequest) CanReject() bool {
	return pr.Status == PRStatusPending
}

// CanConvertToPO checks if a PR can be converted to PO
func (pr *PurchaseRequest) CanConvertToPO() bool {
	return pr.Status == PRStatusApproved
}

// CanEdit checks if a PR can be edited
func (pr *PurchaseRequest) CanEdit() bool {
	return pr.Status == PRStatusDraft
}

// CanCancel checks if a PR can be canceled
func (pr *PurchaseRequest) CanCancel() bool {
	return pr.Status == PRStatusDraft || pr.Status == PRStatusPending
}

// CalculateTotal calculates the total estimate
func (pr *PurchaseRequest) CalculateTotal() {
	var total float64
	for _, item := range pr.Items {
		total += item.LineTotal
	}
	pr.TotalEstimate = total
}
