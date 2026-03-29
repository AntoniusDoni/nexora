package repository

import (
	"context"

	"gorm.io/gorm"

	"github.com/your-org/nexora/internal/domain/entity"
	domainRepo "github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
)

// RoleRepositoryImpl implements RoleRepository
type RoleRepositoryImpl struct {
	db *gorm.DB
}

// NewRoleRepository creates a new RoleRepository
func NewRoleRepository(db *gorm.DB) domainRepo.RoleRepository {
	return &RoleRepositoryImpl{db: db}
}

func (r *RoleRepositoryImpl) Create(ctx context.Context, role *entity.Role) error {
	return database.GetTx(ctx, r.db).Create(role).Error
}

func (r *RoleRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.Role, error) {
	var role entity.Role
	err := database.GetTx(ctx, r.db).Preload("Permissions").First(&role, id).Error
	return &role, err
}

func (r *RoleRepositoryImpl) GetByName(ctx context.Context, name string) (*entity.Role, error) {
	var role entity.Role
	err := database.GetTx(ctx, r.db).Where("name = ?", name).First(&role).Error
	return &role, err
}

func (r *RoleRepositoryImpl) Update(ctx context.Context, role *entity.Role) error {
	return database.GetTx(ctx, r.db).Save(role).Error
}

func (r *RoleRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.Role{}, id).Error
}

func (r *RoleRepositoryImpl) List(ctx context.Context, filter domainRepo.RoleFilter) ([]entity.Role, int64, error) {
	var roles []entity.Role
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.Role{})

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", search, search)
	}
	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}
	if filter.IsSystem != nil {
		query = query.Where("is_system = ?", *filter.IsSystem)
	}

	query.Count(&total)

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&roles).Error
	return roles, total, err
}

func (r *RoleRepositoryImpl) GetAll(ctx context.Context) ([]entity.Role, error) {
	var roles []entity.Role
	err := database.GetTx(ctx, r.db).Where("is_active = ?", true).Find(&roles).Error
	return roles, err
}

func (r *RoleRepositoryImpl) ExistsByName(ctx context.Context, name string) (bool, error) {
	var count int64
	err := database.GetTx(ctx, r.db).Model(&entity.Role{}).Where("name = ?", name).Count(&count).Error
	return count > 0, err
}

// AssignPermissions assigns permissions to a role
func (r *RoleRepositoryImpl) AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	// Clear existing permissions
	if err := database.GetTx(ctx, r.db).Where("role_id = ?", roleID).Delete(&entity.RolePermission{}).Error; err != nil {
		return err
	}

	// Assign new permissions
	for _, permID := range permissionIDs {
		rp := &entity.RolePermission{
			RoleID:       roleID,
			PermissionID: permID,
		}
		if err := database.GetTx(ctx, r.db).Create(rp).Error; err != nil {
			return err
		}
	}

	return nil
}

// GetAllPermissions returns all permissions
func (r *RoleRepositoryImpl) GetAllPermissions(ctx context.Context) ([]entity.Permission, error) {
	var permissions []entity.Permission
	err := database.GetTx(ctx, r.db).Find(&permissions).Error
	return permissions, err
}

// SessionRepositoryImpl implements UserSessionRepository
type SessionRepositoryImpl struct {
	db *gorm.DB
}

// NewSessionRepository creates a new SessionRepository
func NewSessionRepository(db *gorm.DB) domainRepo.UserSessionRepository {
	return &SessionRepositoryImpl{db: db}
}

func (r *SessionRepositoryImpl) Create(ctx context.Context, session *entity.UserSession) error {
	return database.GetTx(ctx, r.db).Create(session).Error
}

func (r *SessionRepositoryImpl) GetByToken(ctx context.Context, accessToken string) (*entity.UserSession, error) {
	var session entity.UserSession
	err := database.GetTx(ctx, r.db).Where("access_token = ?", accessToken).First(&session).Error
	return &session, err
}

func (r *SessionRepositoryImpl) GetByRefreshToken(ctx context.Context, refreshToken string) (*entity.UserSession, error) {
	var session entity.UserSession
	err := database.GetTx(ctx, r.db).Where("refresh_token = ?", refreshToken).First(&session).Error
	return &session, err
}

func (r *SessionRepositoryImpl) GetByUserID(ctx context.Context, userID string) ([]entity.UserSession, error) {
	var sessions []entity.UserSession
	err := database.GetTx(ctx, r.db).Where("user_id = ?", userID).Find(&sessions).Error
	return sessions, err
}

func (r *SessionRepositoryImpl) Revoke(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Model(&entity.UserSession{}).Where("id = ?", id).Update("revoked_at", gorm.Expr("NOW()")).Error
}

func (r *SessionRepositoryImpl) RevokeAllForUser(ctx context.Context, userID string) error {
	return database.GetTx(ctx, r.db).Model(&entity.UserSession{}).Where("user_id = ?", userID).Update("revoked_at", gorm.Expr("NOW()")).Error
}

func (r *SessionRepositoryImpl) RevokeAllByUserID(ctx context.Context, userID string) error {
	return database.GetTx(ctx, r.db).Model(&entity.UserSession{}).Where("user_id = ?", userID).Update("revoked_at", gorm.Expr("NOW()")).Error
}

func (r *SessionRepositoryImpl) DeleteExpired(ctx context.Context) error {
	return database.GetTx(ctx, r.db).Where("expires_at < NOW()").Delete(&entity.UserSession{}).Error
}
