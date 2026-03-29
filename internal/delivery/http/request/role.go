package request

// CreateRoleRequest for creating a new role
type CreateRoleRequest struct {
	Name        string   `json:"name" binding:"required,min=2,max=50"`
	Description string   `json:"description" binding:"omitempty,max=200"`
	Level       int      `json:"level" binding:"required,min=0,max=100"`
	Permissions []string `json:"permissions" binding:"omitempty,dive,min=1"`
}

// UpdateRoleRequest for updating a role
type UpdateRoleRequest struct {
	Name        string `json:"name" binding:"omitempty,min=2,max=50"`
	Description string `json:"description" binding:"omitempty,max=200"`
	Level       int    `json:"level" binding:"omitempty,min=0,max=100"`
	IsActive    *bool  `json:"is_active" binding:"omitempty"`
}

// AssignPermissionsRequest for assigning permissions to role
type AssignPermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids" binding:"required,min=1,dive,min=1"`
}

// RemovePermissionsRequest for removing permissions from role
type RemovePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids" binding:"required,min=1,dive,min=1"`
}

// ListRolesRequest for listing roles with filters
type ListRolesRequest struct {
	Pagination
	Search   string `form:"search" json:"search"`
	IsActive *bool  `form:"is_active" json:"is_active"`
	IsSystem *bool  `form:"is_system" json:"is_system"`
}

// ListPermissionsRequest for listing permissions with filters
type ListPermissionsRequest struct {
	Pagination
	Module   string `form:"module" json:"module"`
	Resource string `form:"resource" json:"resource"`
}
