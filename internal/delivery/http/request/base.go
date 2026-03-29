package request

// Pagination holds pagination parameters
type Pagination struct {
	Page    int `form:"page" json:"page" binding:"omitempty,min=1"`
	PerPage int `form:"per_page" json:"per_page" binding:"omitempty,min=1,max=100"`
}

// GetPage returns page number with default value
func (p *Pagination) GetPage() int {
	if p.Page <= 0 {
		return 1
	}
	return p.Page
}

// GetPerPage returns per page with default value
func (p *Pagination) GetPerPage() int {
	if p.PerPage <= 0 {
		return 20
	}
	return p.PerPage
}

// GetOffset calculates offset for database query
func (p *Pagination) GetOffset() int {
	return (p.GetPage() - 1) * p.GetPerPage()
}

// Sort holds sorting parameters
type Sort struct {
	SortBy    string `form:"sort_by" json:"sort_by"`
	SortOrder string `form:"sort_order" json:"sort_order" binding:"omitempty,oneof=asc desc"`
}

// GetSortOrder returns sort order with default value
func (s *Sort) GetSortOrder() string {
	if s.SortOrder == "" {
		return "asc"
	}
	return s.SortOrder
}

// DateRange holds date range filter
type DateRange struct {
	StartDate string `form:"start_date" json:"start_date" binding:"omitempty,datetime=2006-01-02"`
	EndDate   string `form:"end_date" json:"end_date" binding:"omitempty,datetime=2006-01-02"`
}

// IDParam holds ID parameter from URL
type IDParam struct {
	ID string `uri:"id" binding:"required,min=1"`
}
