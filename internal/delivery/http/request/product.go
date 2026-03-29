package request

import "encoding/json"

// CreateCategoryRequest for creating a new category
type CreateCategoryRequest struct {
	ParentID    *string `json:"parent_id" binding:"omitempty,min=1"`
	Name        string  `json:"name" binding:"required,min=2,max=100"`
	Description string  `json:"description" binding:"omitempty,max=500"`
	ImageURL    string  `json:"image_url" binding:"omitempty,url"`
	SortOrder   int     `json:"sort_order" binding:"omitempty,min=0"`
	IsActive    *bool   `json:"is_active"`
}

// UpdateCategoryRequest for updating a category
type UpdateCategoryRequest struct {
	ParentID    *string `json:"parent_id" binding:"omitempty,min=1"`
	Name        string  `json:"name" binding:"omitempty,min=2,max=100"`
	Description string  `json:"description" binding:"omitempty,max=500"`
	ImageURL    string  `json:"image_url" binding:"omitempty,url"`
	SortOrder   *int    `json:"sort_order" binding:"omitempty,min=0"`
	IsActive    *bool   `json:"is_active"`
}

// ListCategoriesRequest for listing categories with filters
type ListCategoriesRequest struct {
	Pagination
	Search   string  `form:"search" json:"search"`
	ParentID *string `form:"parent_id" json:"parent_id"`
	IsActive *bool   `form:"is_active" json:"is_active"`
	Flat     bool    `form:"flat" json:"flat"` // If true, return flat list; otherwise tree
}

// CreateProductRequest for creating a new product
type CreateProductRequest struct {
	CategoryID     *string                       `json:"category_id" binding:"omitempty,min=1"`
	SKU            string                        `json:"sku" binding:"required,min=1,max=50"`
	Barcode        string                        `json:"barcode" binding:"omitempty,max=100"`
	Name           string                        `json:"name" binding:"required,min=2,max=200"`
	Description    string                        `json:"description" binding:"omitempty,max=2000"`
	BasePrice      float64                       `json:"base_price" binding:"required,min=0"`
	CostPrice      float64                       `json:"cost_price" binding:"required,min=0"`
	Unit           string                        `json:"unit" binding:"required,max=20"`
	TrackInventory *bool                         `json:"track_inventory"`
	IsActive       *bool                         `json:"is_active"`
	Attributes     json.RawMessage               `json:"attributes" binding:"omitempty"`
	Variants       []CreateProductVariantRequest `json:"variants" binding:"omitempty,dive"`
	Images         []CreateProductImageRequest   `json:"images" binding:"omitempty,dive"`
}

// UpdateProductRequest for updating a product
type UpdateProductRequest struct {
	CategoryID     *string         `json:"category_id" binding:"omitempty,min=1"`
	SKU            string          `json:"sku" binding:"omitempty,min=1,max=50"`
	Barcode        string          `json:"barcode" binding:"omitempty,max=100"`
	Name           string          `json:"name" binding:"omitempty,min=2,max=200"`
	Description    string          `json:"description" binding:"omitempty,max=2000"`
	BasePrice      *float64        `json:"base_price" binding:"omitempty,min=0"`
	CostPrice      *float64        `json:"cost_price" binding:"omitempty,min=0"`
	Unit           string          `json:"unit" binding:"omitempty,max=20"`
	TrackInventory *bool           `json:"track_inventory"`
	IsActive       *bool           `json:"is_active"`
	Attributes     json.RawMessage `json:"attributes" binding:"omitempty"`
}

// CreateProductVariantRequest for creating a product variant
type CreateProductVariantRequest struct {
	SKU             string          `json:"sku" binding:"required,min=1,max=50"`
	VariantName     string          `json:"variant_name" binding:"required,min=1,max=100"`
	PriceAdjustment float64         `json:"price_adjustment"`
	CostAdjustment  float64         `json:"cost_adjustment"`
	Attributes      json.RawMessage `json:"attributes" binding:"omitempty"`
	IsActive        *bool           `json:"is_active"`
}

// UpdateProductVariantRequest for updating a product variant
type UpdateProductVariantRequest struct {
	SKU             string          `json:"sku" binding:"omitempty,min=1,max=50"`
	VariantName     string          `json:"variant_name" binding:"omitempty,min=1,max=100"`
	PriceAdjustment *float64        `json:"price_adjustment"`
	CostAdjustment  *float64        `json:"cost_adjustment"`
	Attributes      json.RawMessage `json:"attributes" binding:"omitempty"`
	IsActive        *bool           `json:"is_active"`
}

// CreateProductImageRequest for adding product image
type CreateProductImageRequest struct {
	ImageURL  string `json:"image_url" binding:"required,url"`
	SortOrder int    `json:"sort_order" binding:"omitempty,min=0"`
	IsPrimary bool   `json:"is_primary"`
}

// ListProductsRequest for listing products with filters
type ListProductsRequest struct {
	Pagination
	Sort
	Search     string  `form:"search" json:"search"`
	CategoryID *string `form:"category_id" json:"category_id"`
	IsActive   *bool   `form:"is_active" json:"is_active"`
	MinPrice   float64 `form:"min_price" json:"min_price"`
	MaxPrice   float64 `form:"max_price" json:"max_price"`
	HasStock   *bool   `form:"has_stock" json:"has_stock"`
}
