package user

import (
	"context"

	"github.com/your-org/nexora/internal/domain/entity"
	"github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/database"
	"github.com/your-org/nexora/internal/pkg/errs"
	"github.com/your-org/nexora/internal/pkg/hash"
)

type UseCase interface {
	Create(ctx context.Context, input CreateUserInput) (*entity.User, error)
	GetByID(ctx context.Context, id string) (*entity.User, error)
	List(ctx context.Context, filter ListUserInput) ([]entity.User, int64, error)
	Update(ctx context.Context, id string, input UpdateUserInput) (*entity.User, error)
	Delete(ctx context.Context, id string) error
	AssignRole(ctx context.Context, userID string, input AssignRoleInput) error
	RemoveRole(ctx context.Context, userID string, roleID string, outletID *string) error
	CreateRole(ctx context.Context, input CreateRoleInput) (*entity.Role, error)
	GetRoleByID(ctx context.Context, id string) (*entity.Role, error)
	ListRoles(ctx context.Context, filter ListRoleInput) ([]entity.Role, int64, error)
	UpdateRole(ctx context.Context, id string, input UpdateRoleInput) (*entity.Role, error)
	DeleteRole(ctx context.Context, id string) error
	AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error
	ListPermissions(ctx context.Context) ([]entity.Permission, error)
}

type useCase struct {
	userRepo repository.UserRepository
	roleRepo repository.RoleRepository
	txMgr    *database.TransactionManager
}

func NewUseCase(
	userRepo repository.UserRepository,
	roleRepo repository.RoleRepository,
	txMgr *database.TransactionManager,
) UseCase {
	return &useCase{userRepo: userRepo, roleRepo: roleRepo, txMgr: txMgr}
}

func (u *useCase) Create(ctx context.Context, input CreateUserInput) (*entity.User, error) {
	exists, err := u.userRepo.ExistsByEmail(ctx, input.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errs.NewConflictError("Email already exists")
	}

	passwordHash, err := hash.HashPassword(input.Password)
	if err != nil {
		return nil, errs.NewInternalError("Failed to hash password")
	}

	user := &entity.User{
		FullName:     input.FullName,
		Email:        input.Email,
		Phone:        input.Phone,
		PasswordHash: passwordHash,
		Status:       entity.UserStatusActive,
	}

	if err := u.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (u *useCase) GetByID(ctx context.Context, id string) (*entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("User")
	}
	return user, nil
}

func (u *useCase) List(ctx context.Context, filter ListUserInput) ([]entity.User, int64, error) {
	repoFilter := repository.UserFilter{
		Search:   filter.Search,
		Status:   filter.Status,
		RoleID:   filter.RoleID,
		OutletID: filter.OutletID,
		Limit:    filter.PerPage,
		Offset:   (filter.Page - 1) * filter.PerPage,
		SortBy:   filter.SortBy,
		SortDir:  filter.SortOrder,
	}
	return u.userRepo.List(ctx, repoFilter)
}

func (u *useCase) Update(ctx context.Context, id string, input UpdateUserInput) (*entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("User")
	}

	if input.FullName != "" {
		user.FullName = input.FullName
	}
	if input.Phone != "" {
		user.Phone = input.Phone
	}
	if input.Status != "" {
		user.Status = entity.UserStatus(input.Status)
	}
	if input.AvatarURL != "" {
		user.AvatarURL = input.AvatarURL
	}

	if err := u.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (u *useCase) Delete(ctx context.Context, id string) error {
	_, err := u.userRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("User")
	}
	return u.userRepo.Delete(ctx, id)
}

func (u *useCase) AssignRole(ctx context.Context, userID string, input AssignRoleInput) error {
	_, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errs.NewNotFoundError("User")
	}

	_, err = u.roleRepo.GetByID(ctx, input.RoleID)
	if err != nil {
		return errs.NewNotFoundError("Role")
	}

	userRole := &entity.UserRole{
		UserID:   userID,
		RoleID:   input.RoleID,
		OutletID: input.OutletID,
	}
	return u.userRepo.AssignRole(ctx, userRole)
}

func (u *useCase) RemoveRole(ctx context.Context, userID, roleID string, outletID *string) error {
	if outletID == nil {
		return errs.NewBadRequestError("Outlet ID is required")
	}
	return u.userRepo.RemoveRole(ctx, userID, *outletID)
}

func (u *useCase) CreateRole(ctx context.Context, input CreateRoleInput) (*entity.Role, error) {
	exists, err := u.roleRepo.ExistsByName(ctx, input.Name)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, errs.NewConflictError("Role name already exists")
	}

	role := &entity.Role{
		Name:        input.Name,
		Description: input.Description,
		Level:       input.Level,
		IsActive:    true,
	}

	if err := u.roleRepo.Create(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (u *useCase) GetRoleByID(ctx context.Context, id string) (*entity.Role, error) {
	role, err := u.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Role")
	}
	return role, nil
}

func (u *useCase) ListRoles(ctx context.Context, filter ListRoleInput) ([]entity.Role, int64, error) {
	repoFilter := repository.RoleFilter{
		Search:   filter.Search,
		IsActive: filter.IsActive,
		IsSystem: filter.IsSystem,
		Limit:    filter.PerPage,
		Offset:   (filter.Page - 1) * filter.PerPage,
	}
	return u.roleRepo.List(ctx, repoFilter)
}

func (u *useCase) UpdateRole(ctx context.Context, id string, input UpdateRoleInput) (*entity.Role, error) {
	role, err := u.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.NewNotFoundError("Role")
	}

	if role.IsSystem {
		return nil, errs.NewForbiddenError("Cannot modify system role")
	}

	if input.Name != "" {
		role.Name = input.Name
	}
	if input.Description != "" {
		role.Description = input.Description
	}
	if input.Level > 0 {
		role.Level = input.Level
	}
	if input.IsActive != nil {
		role.IsActive = *input.IsActive
	}

	if err := u.roleRepo.Update(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (u *useCase) DeleteRole(ctx context.Context, id string) error {
	role, err := u.roleRepo.GetByID(ctx, id)
	if err != nil {
		return errs.NewNotFoundError("Role")
	}

	if role.IsSystem {
		return errs.NewForbiddenError("Cannot delete system role")
	}
	return u.roleRepo.Delete(ctx, id)
}

func (u *useCase) AssignPermissions(ctx context.Context, roleID string, permissionIDs []string) error {
	role, err := u.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return errs.NewNotFoundError("Role")
	}

	if role.IsSystem {
		return errs.NewForbiddenError("Cannot modify system role permissions")
	}
	return u.roleRepo.AssignPermissions(ctx, roleID, permissionIDs)
}

func (u *useCase) ListPermissions(ctx context.Context) ([]entity.Permission, error) {
	return u.roleRepo.GetAllPermissions(ctx)
}
