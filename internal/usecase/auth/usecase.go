package auth

import (
	"context"
	"time"

	"github.com/your-org/nexora/internal/domain/entity"
	"github.com/your-org/nexora/internal/domain/repository"
	"github.com/your-org/nexora/internal/infrastructure/cache"
	"github.com/your-org/nexora/internal/pkg/errs"
	"github.com/your-org/nexora/internal/pkg/hash"
	"github.com/your-org/nexora/internal/pkg/jwt"
)

type UseCase interface {
	Login(ctx context.Context, input LoginInput) (*LoginOutput, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenOutput, error)
	Logout(ctx context.Context, userID string, accessToken string) error
	GetCurrentUser(ctx context.Context, userID string) (*entity.User, error)
}

type useCase struct {
	userRepo    repository.UserRepository
	sessionRepo repository.UserSessionRepository
	roleRepo    repository.RoleRepository
	jwtService  jwt.Service
	cache       *cache.Redis
}

func NewUseCase(
	userRepo repository.UserRepository,
	sessionRepo repository.UserSessionRepository,
	roleRepo repository.RoleRepository,
	jwtService jwt.Service,
	cache *cache.Redis,
) UseCase {
	return &useCase{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		roleRepo:    roleRepo,
		jwtService:  jwtService,
		cache:       cache,
	}
}

func (u *useCase) Login(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	// Find user by email
	user, err := u.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		return nil, errs.NewUnauthorizedError("Invalid email or password")
	}

	if user.Status != entity.UserStatusActive {
		return nil, errs.NewUnauthorizedError("Account is not active")
	}

	// Verify password
	if !hash.CheckPassword(input.Password, user.PasswordHash) {
		return nil, errs.NewUnauthorizedError("Invalid email or password")
	}

	// Get user's primary outlet or use provided outlet
	outletID := input.OutletID
	if outletID == "" {
		outletID = u.getPrimaryOutletID(user)
	}
	if outletID == "" {
		return nil, errs.NewUnauthorizedError("User has no outlet assigned")
	}

	// Get user's role for this outlet (single role)
	userRole, err := u.userRepo.GetUserRole(ctx, user.ID, outletID)
	if err != nil {
		return nil, errs.NewUnauthorizedError("User has no role assigned for this outlet")
	}

	// Check if role is expired
	if userRole.IsExpired() {
		return nil, errs.NewUnauthorizedError("Role assignment has expired")
	}

	// Load role with permissions
	role, err := u.roleRepo.GetByID(ctx, userRole.RoleID)
	if err != nil {
		return nil, errs.NewInternalError("Failed to load role")
	}

	if !role.IsActive {
		return nil, errs.NewUnauthorizedError("Role is not active")
	}

	userRole.Role = role
	user.Role = userRole

	// Build token payload
	payload := jwt.TokenPayload{
		UserID:      user.ID,
		Email:       user.Email,
		OutletID:    outletID,
		RoleID:      role.ID,
		RoleName:    role.Name,
		RoleLevel:   role.Level,
		Permissions: user.GetPermissions(),
		Menus:       role.GetAllowedMenus(),
	}

	// Generate tokens
	accessToken, err := u.jwtService.GenerateAccessToken(payload)
	if err != nil {
		return nil, errs.NewInternalError("Failed to generate access token")
	}

	refreshToken, err := u.jwtService.GenerateRefreshToken(user.ID, outletID)
	if err != nil {
		return nil, errs.NewInternalError("Failed to generate refresh token")
	}

	// Save session
	session := &entity.UserSession{
		UserID:       user.ID,
		OutletID:     outletID,
		RoleID:       role.ID,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		IPAddress:    input.IPAddress,
		UserAgent:    input.UserAgent,
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour),
	}

	if err := u.sessionRepo.Create(ctx, session); err != nil {
		return nil, errs.NewInternalError("Failed to save session")
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	_ = u.userRepo.UpdateLastLogin(ctx, user.ID) //nolint:errcheck // Non-critical operation

	return &LoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600,
		User:         user,
		Role: RoleInfo{
			ID:    role.ID,
			Name:  role.Name,
			Level: role.Level,
		},
		Outlet: OutletInfo{
			ID: outletID,
		},
		Menus: role.GetAllowedMenus(),
	}, nil
}

func (u *useCase) RefreshToken(ctx context.Context, refreshToken string) (*TokenOutput, error) {
	// Validate refresh token
	claims, err := u.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return nil, errs.NewUnauthorizedError("Invalid or expired refresh token")
	}

	// Get session
	session, err := u.sessionRepo.GetByRefreshToken(ctx, refreshToken)
	if err != nil {
		return nil, errs.NewUnauthorizedError("Session not found")
	}

	if session.RevokedAt != nil {
		return nil, errs.NewUnauthorizedError("Session has been revoked")
	}

	// Get user
	user, err := u.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, errs.NewUnauthorizedError("User not found")
	}

	if user.Status != entity.UserStatusActive {
		return nil, errs.NewUnauthorizedError("Account is not active")
	}

	// Get user's role for this outlet
	userRole, err := u.userRepo.GetUserRole(ctx, user.ID, claims.OutletID)
	if err != nil {
		return nil, errs.NewUnauthorizedError("User role not found")
	}

	if userRole.IsExpired() {
		return nil, errs.NewUnauthorizedError("Role assignment has expired")
	}

	role, err := u.roleRepo.GetByID(ctx, userRole.RoleID)
	if err != nil {
		return nil, errs.NewInternalError("Failed to load role")
	}

	userRole.Role = role
	user.Role = userRole

	// Build token payload
	payload := jwt.TokenPayload{
		UserID:      user.ID,
		Email:       user.Email,
		OutletID:    claims.OutletID,
		RoleID:      role.ID,
		RoleName:    role.Name,
		RoleLevel:   role.Level,
		Permissions: user.GetPermissions(),
		Menus:       role.GetAllowedMenus(),
	}

	// Generate new access token
	accessToken, err := u.jwtService.GenerateAccessToken(payload)
	if err != nil {
		return nil, errs.NewInternalError("Failed to generate access token")
	}

	return &TokenOutput{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   3600,
		Menus:       role.GetAllowedMenus(),
	}, nil
}

func (u *useCase) Logout(ctx context.Context, userID, accessToken string) error {
	session, err := u.sessionRepo.GetByToken(ctx, accessToken)
	if err != nil {
		// Session not found or already expired - consider logout successful
		return nil //nolint:nilerr // Intentionally return nil when session not found
	}

	if session.UserID != userID {
		return errs.NewForbiddenError("Cannot logout other user's session")
	}

	return u.sessionRepo.Revoke(ctx, session.ID)
}

func (u *useCase) GetCurrentUser(ctx context.Context, userID string) (*entity.User, error) {
	user, err := u.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errs.NewNotFoundError("User")
	}
	return user, nil
}

func (u *useCase) getPrimaryOutletID(user *entity.User) string {
	for _, uo := range user.Outlets {
		if uo.IsPrimary {
			return uo.OutletID
		}
	}
	if len(user.Outlets) > 0 {
		return user.Outlets[0].OutletID
	}
	return ""
}
