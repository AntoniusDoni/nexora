package repository

import (
	"context"

	"github.com/your-org/nexora/internal/domain/entity"
)

// RoleRepository defines the interface for role data access
type RoleRepository interface {
	// CRUD operations
	Create(ctx context.Context, role *entity.Role) error
	GetByID(ctx context.Context, id string) (*entity.Role, error)
	GetByName(ctx context.Context, name string) (*entity.Role, error)
	Update(ctx context.Context, role *entity.Role) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter RoleFilter) ([]entity.Role, int64, error)
	GetAll(ctx context.Context) ([]entity.Role, error)
	ExistsByName(ctx context.Context, name string) (bool, error)

	// Permission operations
	AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error
	GetAllPermissions(ctx context.Context) ([]entity.Permission, error)
}

// RoleFilter for filtering role queries
type RoleFilter struct {
	Search   string
	IsActive *bool
	IsSystem *bool
	Limit    int
	Offset   int
}

// PermissionRepository defines the interface for permission data access
type PermissionRepository interface {
	GetByID(ctx context.Context, id string) (*entity.Permission, error)
	GetByIDs(ctx context.Context, ids []string) ([]entity.Permission, error)
	List(ctx context.Context, filter PermissionFilter) ([]entity.Permission, int64, error)
	GetAll(ctx context.Context) ([]entity.Permission, error)
	GetByModule(ctx context.Context, module string) ([]entity.Permission, error)
}

// PermissionFilter for filtering permission queries
type PermissionFilter struct {
	Module   string
	Resource string
	Limit    int
	Offset   int
}

// RolePermissionRepository defines the interface for role-permission mappings
type RolePermissionRepository interface {
	Assign(ctx context.Context, roleID string, permissionIDs []string, grantedBy int64) error
	Remove(ctx context.Context, roleID string, permissionIDs []string) error
	GetByRoleID(ctx context.Context, roleID string) ([]entity.Permission, error)
	RemoveAllByRoleID(ctx context.Context, roleID string) error
}
