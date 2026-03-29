package product

import "encoding/json"

// CreateCategoryInput represents input for creating a category
type CreateCategoryInput struct {
	ParentID    *string `json:"parent_id"`
	Name        string  `json:"name" validate:"required,min=2,max=100"`
	Description string  `json:"description"`
	ImageURL    string  `json:"image_url"`
	SortOrder   int     `json:"sort_order"`
}

// UpdateCategoryInput represents input for updating a category
type UpdateCategoryInput struct {
	ParentID    *string `json:"parent_id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	ImageURL    string  `json:"image_url"`
	SortOrder   *int    `json:"sort_order"`
	IsActive    *bool   `json:"is_active"`
}

// ListCategoryInput represents input for listing categories
type ListCategoryInput struct {
	Search   string
	ParentID *string
	IsActive *bool
	Page     int
	PerPage  int
}

// CreateProductInput represents input for creating a product
type CreateProductInput struct {
	CategoryID     *string         `json:"category_id"`
	SKU            string          `json:"sku" validate:"required,min=1,max=50"`
	Barcode        string          `json:"barcode"`
	Name           string          `json:"name" validate:"required,min=2,max=200"`
	Description    string          `json:"description"`
	BasePrice      float64         `json:"base_price" validate:"required,min=0"`
	CostPrice      float64         `json:"cost_price" validate:"required,min=0"`
	Unit           string          `json:"unit" validate:"required"`
	TrackInventory bool            `json:"track_inventory"`
	Attributes     json.RawMessage `json:"attributes"`
}

// UpdateProductInput represents input for updating a product
type UpdateProductInput struct {
	CategoryID     *string         `json:"category_id"`
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	BasePrice      *float64        `json:"base_price"`
	CostPrice      *float64        `json:"cost_price"`
	Unit           string          `json:"unit"`
	TrackInventory *bool           `json:"track_inventory"`
	IsActive       *bool           `json:"is_active"`
	Attributes     json.RawMessage `json:"attributes"`
}

// ListProductInput represents input for listing products
type ListProductInput struct {
	Search     string
	CategoryID *string
	IsActive   *bool
	MinPrice   float64
	MaxPrice   float64
	Page       int
	PerPage    int
	SortBy     string
	SortOrder  string
}

// CreateVariantInput represents input for creating a variant
type CreateVariantInput struct {
	SKU             string          `json:"sku" validate:"required,min=1,max=50"`
	VariantName     string          `json:"variant_name" validate:"required,min=1,max=100"`
	PriceAdjustment float64         `json:"price_adjustment"`
	CostAdjustment  float64         `json:"cost_adjustment"`
	Attributes      json.RawMessage `json:"attributes"`
}

// UpdateVariantInput represents input for updating a variant
type UpdateVariantInput struct {
	VariantName     string          `json:"variant_name"`
	PriceAdjustment *float64        `json:"price_adjustment"`
	CostAdjustment  *float64        `json:"cost_adjustment"`
	Attributes      json.RawMessage `json:"attributes"`
	IsActive        *bool           `json:"is_active"`
}
