package repository

import (
	"context"

	"github.com/your-org/nexora/internal/domain/entity"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// CRUD operations
	Create(ctx context.Context, user *entity.User) error
	GetByID(ctx context.Context, id string) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) error
	Delete(ctx context.Context, id string) error

	// Query operations
	List(ctx context.Context, filter UserFilter) ([]entity.User, int64, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)

	// Password operations
	UpdatePassword(ctx context.Context, id string, passwordHash string) error
	UpdateLastLogin(ctx context.Context, id string) error

	// Single role operations (one role per user per outlet)
	GetUserRole(ctx context.Context, userID, outletID string) (*entity.UserRole, error)
	AssignRole(ctx context.Context, userRole *entity.UserRole) error
	RemoveRole(ctx context.Context, userID, outletID string) error
	UpdateRole(ctx context.Context, userID, outletID, newRoleID string) error

	// Outlet operations
	GetUserOutlets(ctx context.Context, userID string) ([]entity.UserOutlet, error)
	AssignOutlet(ctx context.Context, userOutlet *entity.UserOutlet) error
	RemoveOutlet(ctx context.Context, userID, outletID string) error
}

// UserFilter for filtering user queries
type UserFilter struct {
	Search   string
	Status   string
	RoleID   string
	OutletID string
	Limit    int
	Offset   int
	SortBy   string
	SortDir  string
}

// UserSessionRepository defines the interface for user session data access
type UserSessionRepository interface {
	Create(ctx context.Context, session *entity.UserSession) error
	GetByToken(ctx context.Context, token string) (*entity.UserSession, error)
	GetByRefreshToken(ctx context.Context, refreshToken string) (*entity.UserSession, error)
	Revoke(ctx context.Context, id string) error
	RevokeAllForUser(ctx context.Context, userID string) error
}
