package entity

// Category represents a product category
type Category struct {
	IDField
	ParentID    *string `json:"parent_id,omitempty" gorm:"type:uuid"`
	Name        string  `json:"name" gorm:"size:100;not null"`
	Slug        string  `json:"slug" gorm:"size:100;uniqueIndex;not null"`
	Description string  `json:"description,omitempty" gorm:"type:text"`
	ImageURL    string  `json:"image_url,omitempty" gorm:"size:500"`
	SortOrder   int     `json:"sort_order" gorm:"default:0"`
	IsActive    bool    `json:"is_active" gorm:"default:true"`
	TimestampFields

	// Relations
	Parent   *Category  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children []Category `json:"children,omitempty" gorm:"foreignKey:ParentID"`
}

// IsRoot checks if category is a root category (no parent)
func (c *Category) IsRoot() bool {
	return c.ParentID == nil
}

// HasChildren checks if category has child categories
func (c *Category) HasChildren() bool {
	return len(c.Children) > 0
}
