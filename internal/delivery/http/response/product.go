package response

import (
	"encoding/json"
	"time"
)

// CategoryResponse for single category detail
type CategoryResponse struct {
	ID          string          `json:"id"`
	ParentID    *string         `json:"parent_id,omitempty"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Description string          `json:"description,omitempty"`
	ImageURL    string          `json:"image_url,omitempty"`
	SortOrder   int             `json:"sort_order"`
	IsActive    bool            `json:"is_active"`
	Parent      *CategoryBrief  `json:"parent,omitempty"`
	Children    []CategoryBrief `json:"children,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   *time.Time      `json:"updated_at,omitempty"`
}

// CategoryBrief for brief category info
type CategoryBrief struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	IsActive bool   `json:"is_active"`
}

// CategoryListItem for category list
type CategoryListItem struct {
	ID           string    `json:"id"`
	ParentID     *string   `json:"parent_id,omitempty"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	ImageURL     string    `json:"image_url,omitempty"`
	SortOrder    int       `json:"sort_order"`
	IsActive     bool      `json:"is_active"`
	ProductCount int       `json:"product_count"`
	CreatedAt    time.Time `json:"created_at"`
}

// CategoryTreeItem for category tree structure
type CategoryTreeItem struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Slug         string             `json:"slug"`
	IsActive     bool               `json:"is_active"`
	ProductCount int                `json:"product_count"`
	Children     []CategoryTreeItem `json:"children,omitempty"`
}

// ProductResponse for single product detail
type ProductResponse struct {
	ID             string               `json:"id"`
	CategoryID     *string              `json:"category_id,omitempty"`
	SKU            string               `json:"sku"`
	Barcode        string               `json:"barcode,omitempty"`
	Name           string               `json:"name"`
	Description    string               `json:"description,omitempty"`
	BasePrice      float64              `json:"base_price"`
	CostPrice      float64              `json:"cost_price"`
	Unit           string               `json:"unit"`
	TrackInventory bool                 `json:"track_inventory"`
	IsActive       bool                 `json:"is_active"`
	Attributes     json.RawMessage      `json:"attributes,omitempty"`
	Category       *CategoryBrief       `json:"category,omitempty"`
	Variants       []ProductVariantItem `json:"variants,omitempty"`
	Images         []ProductImageItem   `json:"images,omitempty"`
	CreatedAt      time.Time            `json:"created_at"`
	UpdatedAt      *time.Time           `json:"updated_at,omitempty"`
}

// ProductListItem for product list
type ProductListItem struct {
	ID             string    `json:"id"`
	SKU            string    `json:"sku"`
	Barcode        string    `json:"barcode,omitempty"`
	Name           string    `json:"name"`
	BasePrice      float64   `json:"base_price"`
	CostPrice      float64   `json:"cost_price"`
	Unit           string    `json:"unit"`
	TrackInventory bool      `json:"track_inventory"`
	IsActive       bool      `json:"is_active"`
	CategoryName   string    `json:"category_name,omitempty"`
	PrimaryImage   string    `json:"primary_image,omitempty"`
	VariantCount   int       `json:"variant_count"`
	StockQty       float64   `json:"stock_qty,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// ProductVariantItem for product variant info
type ProductVariantItem struct {
	ID              string          `json:"id"`
	SKU             string          `json:"sku"`
	VariantName     string          `json:"variant_name"`
	PriceAdjustment float64         `json:"price_adjustment"`
	CostAdjustment  float64         `json:"cost_adjustment"`
	FinalPrice      float64         `json:"final_price"`
	FinalCost       float64         `json:"final_cost"`
	Attributes      json.RawMessage `json:"attributes,omitempty"`
	IsActive        bool            `json:"is_active"`
	StockQty        float64         `json:"stock_qty,omitempty"`
}

// ProductImageItem for product image info
type ProductImageItem struct {
	ID        string `json:"id"`
	ImageURL  string `json:"image_url"`
	SortOrder int    `json:"sort_order"`
	IsPrimary bool   `json:"is_primary"`
}

// ProductBrief for brief product info (used in other modules)
type ProductBrief struct {
	ID        string  `json:"id"`
	SKU       string  `json:"sku"`
	Name      string  `json:"name"`
	BasePrice float64 `json:"base_price"`
	CostPrice float64 `json:"cost_price"`
	Unit      string  `json:"unit"`
}
