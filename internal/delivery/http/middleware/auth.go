package middleware

import (
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/pkg/errs"
	"github.com/your-org/nexora/internal/pkg/jwt"
)

// Context keys for user data
const (
	CtxUserID      = "user_id"
	CtxEmail       = "email"
	CtxOutletID    = "outlet_id"
	CtxRoleID      = "role_id"
	CtxRoleName    = "role_name"
	CtxRoleLevel   = "role_level"
	CtxPermissions = "permissions"
	CtxMenus       = "menus"
)

// Auth middleware validates JWT token and sets user context
func Auth(jwtService jwt.Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return errs.NewUnauthorizedError("Missing authorization header")
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				return errs.NewUnauthorizedError("Invalid authorization format")
			}

			claims, err := jwtService.ValidateAccessToken(parts[1])
			if err != nil {
				return errs.NewUnauthorizedError("Invalid or expired token")
			}

			// Set all user context from JWT claims
			c.Set(CtxUserID, claims.UserID)
			c.Set(CtxEmail, claims.Email)
			c.Set(CtxOutletID, claims.OutletID)
			c.Set(CtxRoleID, claims.RoleID)
			c.Set(CtxRoleName, claims.RoleName)
			c.Set(CtxRoleLevel, claims.RoleLevel)
			c.Set(CtxPermissions, claims.Permissions)
			c.Set(CtxMenus, claims.Menus)

			return next(c)
		}
	}
}

// RequirePermission checks if user has required permission
func RequirePermission(resource, action string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !HasPermission(c, resource, action) {
				return errs.NewForbiddenError("You don't have permission to " + action + " " + resource)
			}
			return next(c)
		}
	}
}

// RequireAnyPermission checks if user has any of the required permissions
func RequireAnyPermission(perms ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			for _, perm := range perms {
				parts := strings.Split(perm, ":")
				if len(parts) == 2 && HasPermission(c, parts[0], parts[1]) {
					return next(c)
				}
			}
			return errs.NewForbiddenError("Insufficient permissions")
		}
	}
}

// RequireRole checks if user has the required role
func RequireRole(roles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userRole := GetRoleName(c)
			for _, role := range roles {
				if userRole == role {
					return next(c)
				}
			}
			return errs.NewForbiddenError("Role not authorized")
		}
	}
}

// RequireRoleLevel checks if user's role level is at least the required level
func RequireRoleLevel(minLevel int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if GetRoleLevel(c) < minLevel {
				return errs.NewForbiddenError("Insufficient role level")
			}
			return next(c)
		}
	}
}

// RequireMenu checks if user has access to a specific menu
func RequireMenu(menu string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if !HasMenuAccess(c, menu) {
				return errs.NewForbiddenError("No access to this feature")
			}
			return next(c)
		}
	}
}

// RequireOutletAccess ensures user is accessing their assigned outlet
func RequireOutletAccess() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userOutletID := GetOutletID(c)
			requestOutletID := getRequestOutletID(c)

			if requestOutletID == 0 || requestOutletID == userOutletID {
				return next(c)
			}

			// Only super_admin/admin can access other outlets
			roleName := GetRoleName(c)
			if roleName != "super_admin" && roleName != "admin" {
				return errs.NewForbiddenError("No access to this outlet")
			}

			return next(c)
		}
	}
}

// Helper functions

func GetUserID(c echo.Context) int64 {
	if id, ok := c.Get(CtxUserID).(int64); ok {
		return id
	}
	return 0
}

func GetOutletID(c echo.Context) int64 {
	if id, ok := c.Get(CtxOutletID).(int64); ok {
		return id
	}
	return 0
}

func GetRoleID(c echo.Context) int64 {
	if id, ok := c.Get(CtxRoleID).(int64); ok {
		return id
	}
	return 0
}

func GetRoleName(c echo.Context) string {
	if name, ok := c.Get(CtxRoleName).(string); ok {
		return name
	}
	return ""
}

func GetRoleLevel(c echo.Context) int {
	if level, ok := c.Get(CtxRoleLevel).(int); ok {
		return level
	}
	return 0
}

func GetPermissions(c echo.Context) map[string][]string {
	if perms, ok := c.Get(CtxPermissions).(map[string][]string); ok {
		return perms
	}
	return nil
}

func GetMenus(c echo.Context) []string {
	if menus, ok := c.Get(CtxMenus).([]string); ok {
		return menus
	}
	return nil
}

func HasPermission(c echo.Context, resource, action string) bool {
	perms := GetPermissions(c)
	if perms == nil {
		return false
	}

	// Check wildcard (super_admin)
	if actions, ok := perms["*"]; ok {
		for _, a := range actions {
			if a == "*" || a == action {
				return true
			}
		}
	}

	// Check specific resource
	if actions, ok := perms[resource]; ok {
		for _, a := range actions {
			if a == action || a == "*" {
				return true
			}
		}
	}

	return false
}

func HasMenuAccess(c echo.Context, menu string) bool {
	menus := GetMenus(c)
	for _, m := range menus {
		if m == menu {
			return true
		}
	}
	return false
}

func getRequestOutletID(c echo.Context) int64 {
	if id := c.Param("outlet_id"); id != "" {
		if val, err := strconv.ParseInt(id, 10, 64); err == nil {
			return val
		}
	}
	if id := c.QueryParam("outlet_id"); id != "" {
		if val, err := strconv.ParseInt(id, 10, 64); err == nil {
			return val
		}
	}
	return 0
}
