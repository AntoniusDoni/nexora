package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/your-org/nexora/internal/domain/entity"
	domainRepo "github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
)

// UserRepositoryImpl implements UserRepository
type UserRepositoryImpl struct {
	db *gorm.DB
}

// NewUserRepository creates a new UserRepository
func NewUserRepository(db *gorm.DB) domainRepo.UserRepository {
	return &UserRepositoryImpl{db: db}
}

func (r *UserRepositoryImpl) Create(ctx context.Context, user *entity.User) error {
	return database.GetTx(ctx, r.db).Create(user).Error
}

func (r *UserRepositoryImpl) GetByID(ctx context.Context, id string) (*entity.User, error) {
	var user entity.User
	err := database.GetTx(ctx, r.db).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	// Load outlets
	r.db.Where("user_id = ?", id).Find(&user.Outlets)
	return &user, nil
}

func (r *UserRepositoryImpl) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	err := database.GetTx(ctx, r.db).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	// Load outlets
	r.db.Where("user_id = ?", user.ID).Find(&user.Outlets)
	return &user, nil
}

func (r *UserRepositoryImpl) Update(ctx context.Context, user *entity.User) error {
	return database.GetTx(ctx, r.db).Save(user).Error
}

func (r *UserRepositoryImpl) Delete(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Delete(&entity.User{}, id).Error
}

func (r *UserRepositoryImpl) List(ctx context.Context, filter domainRepo.UserFilter) ([]entity.User, int64, error) {
	var users []entity.User
	var total int64

	query := database.GetTx(ctx, r.db).Model(&entity.User{})

	if filter.Search != "" {
		search := "%" + filter.Search + "%"
		query = query.Where("full_name ILIKE ? OR email ILIKE ?", search, search)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}

	query.Count(&total)

	if filter.SortBy != "" {
		order := filter.SortBy
		if filter.SortDir == "desc" {
			order += " DESC"
		}
		query = query.Order(order)
	}

	if filter.Limit > 0 {
		query = query.Limit(filter.Limit)
	}
	if filter.Offset > 0 {
		query = query.Offset(filter.Offset)
	}

	err := query.Find(&users).Error
	return users, total, err
}

func (r *UserRepositoryImpl) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var count int64
	err := database.GetTx(ctx, r.db).Model(&entity.User{}).Where("email = ?", email).Count(&count).Error
	return count > 0, err
}

func (r *UserRepositoryImpl) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	return database.GetTx(ctx, r.db).Model(&entity.User{}).Where("id = ?", id).Update("password_hash", passwordHash).Error
}

func (r *UserRepositoryImpl) UpdateLastLogin(ctx context.Context, id string) error {
	return database.GetTx(ctx, r.db).Model(&entity.User{}).Where("id = ?", id).Update("last_login_at", gorm.Expr("NOW()")).Error
}

// GetUserRole returns the single role for a user at a specific outlet
func (r *UserRepositoryImpl) GetUserRole(ctx context.Context, userID, outletID string) (*entity.UserRole, error) {
	var userRole entity.UserRole
	err := database.GetTx(ctx, r.db).
		Preload("Role.Permissions").
		Where("user_id = ? AND outlet_id = ?", userID, outletID).
		First(&userRole).Error
	if err != nil {
		return nil, err
	}
	return &userRole, nil
}

// AssignRole assigns a role to a user at an outlet (replaces existing role)
func (r *UserRepositoryImpl) AssignRole(ctx context.Context, userRole *entity.UserRole) error {
	// Delete existing role for this user at this outlet
	r.db.Where("user_id = ? AND outlet_id = ?", userRole.UserID, userRole.OutletID).Delete(&entity.UserRole{})

	// Assign new role
	userRole.AssignedAt = time.Now()
	return database.GetTx(ctx, r.db).Create(userRole).Error
}

// RemoveRole removes a role from a user at an outlet
func (r *UserRepositoryImpl) RemoveRole(ctx context.Context, userID, outletID string) error {
	return database.GetTx(ctx, r.db).
		Where("user_id = ? AND outlet_id = ?", userID, outletID).
		Delete(&entity.UserRole{}).Error
}

// UpdateRole updates the role for a user at an outlet
func (r *UserRepositoryImpl) UpdateRole(ctx context.Context, userID, outletID, newRoleID string) error {
	return database.GetTx(ctx, r.db).
		Model(&entity.UserRole{}).
		Where("user_id = ? AND outlet_id = ?", userID, outletID).
		Update("role_id", newRoleID).Error
}

// GetUserOutlets returns all outlets assigned to a user
func (r *UserRepositoryImpl) GetUserOutlets(ctx context.Context, userID string) ([]entity.UserOutlet, error) {
	var outlets []entity.UserOutlet
	err := database.GetTx(ctx, r.db).
		Preload("Outlet").
		Where("user_id = ?", userID).
		Find(&outlets).Error
	return outlets, err
}

// AssignOutlet assigns an outlet to a user
func (r *UserRepositoryImpl) AssignOutlet(ctx context.Context, userOutlet *entity.UserOutlet) error {
	userOutlet.AssignedAt = time.Now()
	return database.GetTx(ctx, r.db).Create(userOutlet).Error
}

// RemoveOutlet removes an outlet from a user
func (r *UserRepositoryImpl) RemoveOutlet(ctx context.Context, userID, outletID string) error {
	return database.GetTx(ctx, r.db).
		Where("user_id = ? AND outlet_id = ?", userID, outletID).
		Delete(&entity.UserOutlet{}).Error
}
