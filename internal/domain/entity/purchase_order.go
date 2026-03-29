package entity

import "time"

// PurchaseOrderStatus represents the status of a purchase order
type PurchaseOrderStatus string

const (
	POStatusDraft           PurchaseOrderStatus = "draft"
	POStatusPending         PurchaseOrderStatus = "pending"
	POStatusApproved        PurchaseOrderStatus = "approved"
	POStatusSent            PurchaseOrderStatus = "sent"
	POStatusPartialReceived PurchaseOrderStatus = "partial_received"
	POStatusReceived        PurchaseOrderStatus = "received"
	POStatusCanceled        PurchaseOrderStatus = "canceled"
	POStatusClosed          PurchaseOrderStatus = "closed"
)

// PurchaseOrder represents a purchase order (PO) to supplier
type PurchaseOrder struct {
	IDField
	SupplierID    string              `json:"supplier_id" gorm:"type:uuid;not null;index"`
	OutletID      string              `json:"outlet_id" gorm:"type:uuid;not null;index"`
	WarehouseID   *string             `json:"warehouse_id,omitempty" gorm:"type:uuid"`
	UserID        string              `json:"user_id" gorm:"type:uuid;not null;index"`
	PReferenceID  *string             `json:"pr_reference_id,omitempty" gorm:"type:uuid"`
	PONo          string              `json:"po_no" gorm:"size:50;uniqueIndex;not null"`
	Status        PurchaseOrderStatus `json:"status" gorm:"size:20;default:'draft'"`
	OrderDate     time.Time           `json:"order_date" gorm:"not null"`
	ExpectedDate  *time.Time          `json:"expected_date,omitempty"`
	Subtotal      float64             `json:"subtotal" gorm:"type:decimal(15,2);default:0"`
	TaxTotal      float64             `json:"tax_total" gorm:"type:decimal(15,2);default:0"`
	DiscountTotal float64             `json:"discount_total" gorm:"type:decimal(15,2);default:0"`
	ShippingCost  float64             `json:"shipping_cost" gorm:"type:decimal(15,2);default:0"`
	TotalAmount   float64             `json:"total_amount" gorm:"type:decimal(15,2);default:0"`
	Notes         string              `json:"notes,omitempty" gorm:"type:text"`
	PaymentTerms  string              `json:"payment_terms,omitempty" gorm:"size:50"`
	ApprovedBy    *string             `json:"approved_by,omitempty" gorm:"type:uuid"`
	ApprovedAt    *time.Time          `json:"approved_at,omitempty"`
	ReceivedAt    *time.Time          `json:"received_at,omitempty"`
	ReceivedBy    *string             `json:"received_by,omitempty" gorm:"type:uuid"`
	TimestampFields
	AuditFields

	// Relations
	Items    []PurchaseOrderItem `json:"items,omitempty" gorm:"foreignKey:PurchaseOrderID"`
	Supplier *Supplier           `json:"supplier,omitempty" gorm:"foreignKey:SupplierID"`
}

// PurchaseOrderItem represents an item in a purchase order
type PurchaseOrderItem struct {
	IDField
	PurchaseOrderID string  `json:"purchase_order_id" gorm:"type:uuid;not null;index"`
	ProductID       string  `json:"product_id" gorm:"type:uuid;not null;index"`
	VariantID       *string `json:"variant_id,omitempty" gorm:"type:uuid"`
	QtyOrdered      float64 `json:"qty_ordered" gorm:"type:decimal(15,4);not null"`
	QtyReceived     float64 `json:"qty_received" gorm:"type:decimal(15,4);default:0"`
	UnitCost        float64 `json:"unit_cost" gorm:"type:decimal(15,2);not null"`
	TaxAmount       float64 `json:"tax_amount" gorm:"type:decimal(15,2);default:0"`
	DiscountAmount  float64 `json:"discount_amount" gorm:"type:decimal(15,2);default:0"`
	LineTotal       float64 `json:"line_total" gorm:"type:decimal(15,2);default:0"`
	TimestampFields

	// Relations
	Product *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Variant *ProductVariant `json:"variant,omitempty" gorm:"foreignKey:VariantID"`
}

// CanApprove checks if a PO can be approved
func (po *PurchaseOrder) CanApprove() bool {
	return po.Status == POStatusPending
}

// CanSend checks if a PO can be sent to supplier
func (po *PurchaseOrder) CanSend() bool {
	return po.Status == POStatusApproved
}

// CanReceive checks if a PO can receive goods
func (po *PurchaseOrder) CanReceive() bool {
	return po.Status == POStatusApproved ||
		po.Status == POStatusSent ||
		po.Status == POStatusPartialReceived
}

// CanEdit checks if a PO can be edited
func (po *PurchaseOrder) CanEdit() bool {
	return po.Status == POStatusDraft
}

// CanCancel checks if a PO can be canceled
func (po *PurchaseOrder) CanCancel() bool {
	return po.Status == POStatusDraft || po.Status == POStatusPending
}

// IsFullyReceived checks if all items are received
func (po *PurchaseOrder) IsFullyReceived() bool {
	for _, item := range po.Items {
		if item.QtyReceived < item.QtyOrdered {
			return false
		}
	}
	return len(po.Items) > 0
}

// CalculateTotal calculates the total amount for PO
func (po *PurchaseOrder) CalculateTotal() {
	var subtotal, taxTotal float64
	for _, item := range po.Items {
		subtotal += item.LineTotal
		taxTotal += item.TaxAmount
	}
	po.Subtotal = subtotal
	po.TaxTotal = taxTotal
	po.TotalAmount = po.Subtotal + po.TaxTotal + po.ShippingCost - po.DiscountTotal
}

// GetPendingQty returns pending quantity for an item
func (poi *PurchaseOrderItem) GetPendingQty() float64 {
	return poi.QtyOrdered - poi.QtyReceived
}
