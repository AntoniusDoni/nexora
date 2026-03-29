package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/request"
	"github.com/your-org/nexora/internal/delivery/http/response"
	"github.com/your-org/nexora/internal/usecase/user"
)

// RoleHandler handles role and permission endpoints
type RoleHandler struct {
	userUseCase user.UseCase
}

// NewRoleHandler creates a new RoleHandler
func NewRoleHandler(userUseCase user.UseCase) *RoleHandler {
	return &RoleHandler{userUseCase: userUseCase}
}

// List returns a list of roles
func (h *RoleHandler) List(c echo.Context) error {
	var req request.ListRolesRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := user.ListRoleInput{
		Search:   req.Search,
		IsActive: req.IsActive,
		IsSystem: req.IsSystem,
		Page:     req.GetPage(),
		PerPage:  req.GetPerPage(),
	}

	roles, total, err := h.userUseCase.ListRoles(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(roles, input.Page, input.PerPage, total, ""))
}

// Get returns a role by ID
func (h *RoleHandler) Get(c echo.Context) error {
	id := c.Param("id")

	result, err := h.userUseCase.GetRoleByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, ""))
}

// Create creates a new role
func (h *RoleHandler) Create(c echo.Context) error {
	var req request.CreateRoleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	input := user.CreateRoleInput{
		Name:        req.Name,
		Description: req.Description,
		Level:       req.Level,
		Permissions: req.Permissions,
	}

	result, err := h.userUseCase.CreateRole(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, response.Created(result, "Role created successfully"))
}

// Update updates a role
func (h *RoleHandler) Update(c echo.Context) error {
	id := c.Param("id")

	var req request.UpdateRoleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := user.UpdateRoleInput{
		Name:        req.Name,
		Description: req.Description,
		Level:       req.Level,
		IsActive:    req.IsActive,
	}

	result, err := h.userUseCase.UpdateRole(c.Request().Context(), id, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, "Role updated successfully"))
}

// Delete deletes a role
func (h *RoleHandler) Delete(c echo.Context) error {
	id := c.Param("id")

	if err := h.userUseCase.DeleteRole(c.Request().Context(), id); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Role deleted successfully"))
}

// AssignPermissions assigns permissions to a role
func (h *RoleHandler) AssignPermissions(c echo.Context) error {
	id := c.Param("id")

	var req request.AssignPermissionsRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	if err := h.userUseCase.AssignPermissions(c.Request().Context(), id, req.PermissionIDs); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Permissions assigned successfully"))
}

// ListPermissions returns all available permissions
func (h *RoleHandler) ListPermissions(c echo.Context) error {
	permissions, err := h.userUseCase.ListPermissions(c.Request().Context())
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(permissions, ""))
}
