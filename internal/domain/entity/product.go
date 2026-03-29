package entity

import (
	"encoding/json"
)

// Product represents a product in the catalog
type Product struct {
	IDField
	CategoryID     *string         `json:"category_id,omitempty" gorm:"type:uuid;index"`
	SKU            string          `json:"sku" gorm:"size:50;uniqueIndex;not null"`
	Barcode        string          `json:"barcode,omitempty" gorm:"size:100;uniqueIndex"`
	Name           string          `json:"name" gorm:"size:200;not null"`
	Description    string          `json:"description,omitempty" gorm:"type:text"`
	BasePrice      float64         `json:"base_price" gorm:"type:decimal(15,2);not null"`
	CostPrice      float64         `json:"cost_price" gorm:"type:decimal(15,2);default:0"`
	Unit           string          `json:"unit" gorm:"size:20;default:'pcs'"`
	TrackInventory bool            `json:"track_inventory" gorm:"default:true"`
	IsActive       bool            `json:"is_active" gorm:"default:true"`
	Attributes     json.RawMessage `json:"attributes,omitempty" gorm:"type:jsonb"`
	TimestampFields

	// Relations
	Category *Category        `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Variants []ProductVariant `json:"variants,omitempty" gorm:"foreignKey:ProductID"`
	Images   []ProductImage   `json:"images,omitempty" gorm:"foreignKey:ProductID"`
}

// ProductVariant represents a variant of a product
type ProductVariant struct {
	IDField
	ProductID       string          `json:"product_id" gorm:"type:uuid;not null;index"`
	SKU             string          `json:"sku" gorm:"size:50;uniqueIndex;not null"`
	VariantName     string          `json:"variant_name" gorm:"size:100;not null"`
	PriceAdjustment float64         `json:"price_adjustment" gorm:"type:decimal(15,2);default:0"`
	CostAdjustment  float64         `json:"cost_adjustment" gorm:"type:decimal(15,2);default:0"`
	Attributes      json.RawMessage `json:"attributes,omitempty" gorm:"type:jsonb"`
	IsActive        bool            `json:"is_active" gorm:"default:true"`
	TimestampFields

	// Relations
	Product *Product `json:"product,omitempty" gorm:"foreignKey:ProductID"`
}

// ProductImage represents an image for a product
type ProductImage struct {
	IDField
	ProductID string `json:"product_id" gorm:"type:uuid;not null;index"`
	ImageURL  string `json:"image_url" gorm:"size:500;not null"`
	SortOrder int    `json:"sort_order" gorm:"default:0"`
	IsPrimary bool   `json:"is_primary" gorm:"default:false"`
	TimestampFields
}

// GetFinalPrice calculates the final price for a variant
func (pv *ProductVariant) GetFinalPrice(basePrice float64) float64 {
	return basePrice + pv.PriceAdjustment
}

// GetFinalCost calculates the final cost for a variant
func (pv *ProductVariant) GetFinalCost(baseCost float64) float64 {
	return baseCost + pv.CostAdjustment
}

// HasVariants checks if product has variants
func (p *Product) HasVariants() bool {
	return len(p.Variants) > 0
}

// GetPrimaryImage returns the primary image URL
func (p *Product) GetPrimaryImage() string {
	for _, img := range p.Images {
		if img.IsPrimary {
			return img.ImageURL
		}
	}
	if len(p.Images) > 0 {
		return p.Images[0].ImageURL
	}
	return ""
}
