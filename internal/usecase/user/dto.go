package user

// CreateUserInput represents input for creating a user
type CreateUserInput struct {
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Phone    string `json:"phone" validate:"omitempty,min=10,max=20"`
	Password string `json:"password" validate:"required,min=8"`
}

// UpdateUserInput represents input for updating a user
type UpdateUserInput struct {
	FullName  string `json:"full_name" validate:"omitempty,min=2,max=100"`
	Phone     string `json:"phone" validate:"omitempty,min=10,max=20"`
	Status    string `json:"status" validate:"omitempty,oneof=active inactive suspended"`
	AvatarURL string `json:"avatar_url" validate:"omitempty,url"`
}

// ListUserInput represents input for listing users
type ListUserInput struct {
	Search    string
	Status    string
	RoleID    string
	OutletID  string
	Page      int
	PerPage   int
	SortBy    string
	SortOrder string
}

// AssignRoleInput represents input for assigning a role to user at outlet
type AssignRoleInput struct {
	RoleID   string `json:"role_id" validate:"required"`
	OutletID string `json:"outlet_id" validate:"required"`
}

// CreateRoleInput represents input for creating a role
type CreateRoleInput struct {
	Name        string   `json:"name" validate:"required,min=2,max=50"`
	Description string   `json:"description" validate:"omitempty,max=200"`
	Level       int      `json:"level" validate:"required,min=0,max=100"`
	Permissions []string `json:"permissions" validate:"omitempty"`
}

// UpdateRoleInput represents input for updating a role
type UpdateRoleInput struct {
	Name        string `json:"name" validate:"omitempty,min=2,max=50"`
	Description string `json:"description" validate:"omitempty,max=200"`
	Level       int    `json:"level" validate:"omitempty,min=0,max=100"`
	IsActive    *bool  `json:"is_active"`
}

// ListRoleInput represents input for listing roles
type ListRoleInput struct {
	Search   string
	IsActive *bool
	IsSystem *bool
	Page     int
	PerPage  int
}
