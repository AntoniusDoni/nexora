package response

import "time"

// UserResponse for single user detail
type UserResponse struct {
	ID              string         `json:"id"`
	FullName        string         `json:"full_name"`
	Email           string         `json:"email"`
	Phone           string         `json:"phone,omitempty"`
	Status          string         `json:"status"`
	IsEmailVerified bool           `json:"is_email_verified"`
	AvatarURL       string         `json:"avatar_url,omitempty"`
	LastLoginAt     *time.Time     `json:"last_login_at,omitempty"`
	Roles           []UserRoleItem `json:"roles,omitempty"`
	Outlets         []OutletBrief  `json:"outlets,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       *time.Time     `json:"updated_at,omitempty"`
}

// UserListItem for user list
type UserListItem struct {
	ID          string     `json:"id"`
	FullName    string     `json:"full_name"`
	Email       string     `json:"email"`
	Phone       string     `json:"phone,omitempty"`
	Status      string     `json:"status"`
	AvatarURL   string     `json:"avatar_url,omitempty"`
	PrimaryRole string     `json:"primary_role,omitempty"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// UserRoleItem for user's role info
type UserRoleItem struct {
	ID         string     `json:"id"`
	RoleID     string     `json:"role_id"`
	RoleName   string     `json:"role_name"`
	OutletID   *int64     `json:"outlet_id,omitempty"`
	OutletName string     `json:"outlet_name,omitempty"`
	IsPrimary  bool       `json:"is_primary"`
	AssignedAt time.Time  `json:"assigned_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// OutletBrief for brief outlet info
type OutletBrief struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	IsPrimary bool   `json:"is_primary"`
}
