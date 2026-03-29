package response

import "time"

// RoleResponse for single role detail
type RoleResponse struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Level       int              `json:"level"`
	IsSystem    bool             `json:"is_system"`
	IsActive    bool             `json:"is_active"`
	Permissions []PermissionItem `json:"permissions,omitempty"`
	CreatedAt   time.Time        `json:"created_at"`
	UpdatedAt   *time.Time       `json:"updated_at,omitempty"`
}

// RoleListItem for role list
type RoleListItem struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Description     string    `json:"description,omitempty"`
	Level           int       `json:"level"`
	IsSystem        bool      `json:"is_system"`
	IsActive        bool      `json:"is_active"`
	PermissionCount int       `json:"permission_count"`
	UserCount       int       `json:"user_count"`
	CreatedAt       time.Time `json:"created_at"`
}

// PermissionItem for permission info
type PermissionItem struct {
	ID          string `json:"id"`
	Module      string `json:"module"`
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	Description string `json:"description,omitempty"`
}

// PermissionGroup for grouped permissions by module
type PermissionGroup struct {
	Module      string           `json:"module"`
	Permissions []PermissionItem `json:"permissions"`
}
