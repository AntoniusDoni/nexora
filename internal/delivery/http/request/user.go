package request

// CreateUserRequest for creating a new user
type CreateUserRequest struct {
	FullName string `json:"full_name" binding:"required,min=2,max=100"`
	Email    string `json:"email" binding:"required,email"`
	Phone    string `json:"phone" binding:"omitempty,min=10,max=20"`
	Password string `json:"password" binding:"required,min=8"`
	Status   string `json:"status" binding:"omitempty,oneof=active inactive pending"`
}

// UpdateUserRequest for updating user info
type UpdateUserRequest struct {
	FullName string `json:"full_name" binding:"omitempty,min=2,max=100"`
	Phone    string `json:"phone" binding:"omitempty,min=10,max=20"`
	Status   string `json:"status" binding:"omitempty,oneof=active inactive suspended"`
	Avatar   string `json:"avatar" binding:"omitempty,url"`
}

// AssignRoleRequest for assigning role to user at outlet (single role per outlet)
type AssignRoleRequest struct {
	RoleID   string `json:"role_id" binding:"required,min=1"`
	OutletID string `json:"outlet_id" binding:"required,min=1"`
}

// RemoveRoleRequest for removing role from user at outlet
type RemoveRoleRequest struct {
	OutletID string `json:"outlet_id" binding:"required,min=1"`
}

// AssignOutletRequest for assigning user to outlet
type AssignOutletRequest struct {
	OutletID  string `json:"outlet_id" binding:"required,min=1"`
	IsPrimary bool   `json:"is_primary"`
}

// ListUsersRequest for listing users with filters
type ListUsersRequest struct {
	Pagination
	Sort
	Search   string `form:"search" json:"search"`
	Status   string `form:"status" json:"status" binding:"omitempty,oneof=active inactive suspended pending"`
	RoleID   string `form:"role_id" json:"role_id"`
	OutletID string `form:"outlet_id" json:"outlet_id"`
}
