package entity

import "time"

// Inventory represents stock levels at outlet/warehouse
type Inventory struct {
	IDField
	OutletID     string     `json:"outlet_id" gorm:"type:uuid;not null;index"`
	WarehouseID  *string    `json:"warehouse_id,omitempty" gorm:"type:uuid"`
	ProductID    string     `json:"product_id" gorm:"type:uuid;not null;index"`
	VariantID    *string    `json:"variant_id,omitempty" gorm:"type:uuid"`
	QtyOnHand    float64    `json:"qty_on_hand" gorm:"type:decimal(15,4);default:0"`
	QtyReserved  float64    `json:"qty_reserved" gorm:"type:decimal(15,4);default:0"`
	QtyAvailable float64    `json:"qty_available" gorm:"type:decimal(15,4);default:0"`
	ReorderLevel float64    `json:"reorder_level" gorm:"type:decimal(15,4);default:0"`
	ReorderQty   float64    `json:"reorder_qty" gorm:"type:decimal(15,4);default:0"`
	LastCountAt  *time.Time `json:"last_count_at,omitempty"`
	TimestampFields

	// Relations
	Product *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Variant *ProductVariant `json:"variant,omitempty" gorm:"foreignKey:VariantID"`
}

// StockMovementType represents the type of stock movement
type StockMovementType string

const (
	MovementTypeIn         StockMovementType = "in"
	MovementTypeOut        StockMovementType = "out"
	MovementTypeAdjustment StockMovementType = "adjustment"
	MovementTypeTransfer   StockMovementType = "transfer"
	MovementTypeReserve    StockMovementType = "reserve"
	MovementTypeRelease    StockMovementType = "release"
)

// StockMovement represents a stock movement record
type StockMovement struct {
	IDField
	OutletID      string            `json:"outlet_id" gorm:"type:uuid;not null;index"`
	WarehouseID   *string           `json:"warehouse_id,omitempty" gorm:"type:uuid"`
	ProductID     string            `json:"product_id" gorm:"type:uuid;not null;index"`
	VariantID     *string           `json:"variant_id,omitempty" gorm:"type:uuid"`
	MovementType  StockMovementType `json:"movement_type" gorm:"size:20;not null"`
	Qty           float64           `json:"qty" gorm:"type:decimal(15,4);not null"`
	QtyBefore     float64           `json:"qty_before" gorm:"type:decimal(15,4);not null"`
	QtyAfter      float64           `json:"qty_after" gorm:"type:decimal(15,4);not null"`
	UnitCost      float64           `json:"unit_cost" gorm:"type:decimal(15,2);default:0"`
	ReferenceType string            `json:"reference_type" gorm:"size:50"`
	ReferenceID   string            `json:"reference_id" gorm:"type:uuid"`
	Notes         string            `json:"notes,omitempty" gorm:"type:text"`
	CreatedBy     string            `json:"created_by" gorm:"type:uuid;not null"`
	TimestampFields

	// Relations
	Product *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Variant *ProductVariant `json:"variant,omitempty" gorm:"foreignKey:VariantID"`
}

// NeedsReorder checks if inventory needs reorder
func (i *Inventory) NeedsReorder() bool {
	return i.QtyAvailable <= i.ReorderLevel
}

// UpdateAvailable recalculates available quantity
func (i *Inventory) UpdateAvailable() {
	i.QtyAvailable = i.QtyOnHand - i.QtyReserved
}

// CanFulfill checks if inventory can fulfill requested quantity
func (i *Inventory) CanFulfill(qty float64) bool {
	return i.QtyAvailable >= qty
}
