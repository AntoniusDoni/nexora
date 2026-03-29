package entity

import (
	"time"
)

// UserStatus represents the status of a user
type UserStatus string

const (
	UserStatusActive    UserStatus = "active"
	UserStatusInactive  UserStatus = "inactive"
	UserStatusSuspended UserStatus = "suspended"
	UserStatusPending   UserStatus = "pending"
)

// User represents the user entity
type User struct {
	IDField
	FullName          string     `json:"full_name" gorm:"size:100;not null"`
	Email             string     `json:"email" gorm:"size:100;uniqueIndex;not null"`
	Phone             string     `json:"phone,omitempty" gorm:"size:20"`
	PasswordHash      string     `json:"-" gorm:"size:255;not null"`
	Status            UserStatus `json:"status" gorm:"size:20;default:'active'"`
	IsEmailVerified   bool       `json:"is_email_verified" gorm:"default:false"`
	AvatarURL         string     `json:"avatar_url,omitempty" gorm:"size:500"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
	PasswordChangedAt *time.Time `json:"password_changed_at,omitempty"`
	TimestampFields

	// Relations - Single role per outlet (loaded manually)
	Role    *UserRole    `json:"role,omitempty" gorm:"-"`
	Outlets []UserOutlet `json:"outlets,omitempty" gorm:"-"`
}

// UserRole represents single role assignment for a user at an outlet
type UserRole struct {
	IDField
	UserID     string     `json:"user_id" gorm:"type:uuid;not null;index"`
	RoleID     string     `json:"role_id" gorm:"type:uuid;not null;index"`
	OutletID   string     `json:"outlet_id" gorm:"type:uuid;not null;index"`
	AssignedAt time.Time  `json:"assigned_at" gorm:"autoCreateTime"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	AssignedBy *string    `json:"assigned_by,omitempty" gorm:"type:uuid"`

	// Relations
	Role   *Role   `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Outlet *Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
}

// IsExpired checks if the role assignment has expired
func (ur *UserRole) IsExpired() bool {
	if ur.ExpiresAt == nil {
		return false
	}
	return ur.ExpiresAt.Before(time.Now())
}

// UserOutlet represents outlet assignment for a user
type UserOutlet struct {
	IDField
	UserID     string    `json:"user_id" gorm:"type:uuid;not null;index"`
	OutletID   string    `json:"outlet_id" gorm:"type:uuid;not null;index"`
	IsPrimary  bool      `json:"is_primary" gorm:"default:false"`
	AssignedAt time.Time `json:"assigned_at" gorm:"autoCreateTime"`

	// Relations
	Outlet *Outlet `json:"outlet,omitempty" gorm:"foreignKey:OutletID"`
}

// UserSession represents an active user session
type UserSession struct {
	IDField
	UserID       string     `json:"user_id" gorm:"type:uuid;not null;index"`
	OutletID     string     `json:"outlet_id" gorm:"type:uuid;not null"`
	RoleID       string     `json:"role_id" gorm:"type:uuid;not null"`
	AccessToken  string     `json:"-" gorm:"size:500;not null"`
	RefreshToken string     `json:"-" gorm:"size:500;not null"`
	IPAddress    string     `json:"ip_address" gorm:"size:45"`
	UserAgent    string     `json:"user_agent" gorm:"size:500"`
	ExpiresAt    time.Time  `json:"expires_at" gorm:"not null"`
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`
	TimestampFields
}

// IsActive checks if the user is active
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive && !u.DeletedAt.Valid
}

// HasPermission checks if user has a specific permission through their role
func (u *User) HasPermission(resource, action string) bool {
	if u.Role == nil || u.Role.Role == nil {
		return false
	}
	return u.Role.Role.HasPermission("", resource, action)
}

// GetRoleName returns the role name
func (u *User) GetRoleName() string {
	if u.Role == nil || u.Role.Role == nil {
		return ""
	}
	return u.Role.Role.Name
}

// GetPermissions returns all permissions as map for JWT
func (u *User) GetPermissions() map[string][]string {
	permissions := make(map[string][]string)
	if u.Role == nil || u.Role.Role == nil {
		return permissions
	}
	for _, p := range u.Role.Role.Permissions {
		permissions[p.Resource] = append(permissions[p.Resource], p.Action)
	}
	return permissions
}

// GetMenuAccess returns allowed menus for FE based on role
func (u *User) GetMenuAccess() []string {
	if u.Role == nil || u.Role.Role == nil {
		return []string{}
	}
	return u.Role.Role.GetAllowedMenus()
}
