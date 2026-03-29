package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/request"
	"github.com/your-org/nexora/internal/delivery/http/response"
	"github.com/your-org/nexora/internal/usecase/user"
)

// UserHandler handles user management endpoints
type UserHandler struct {
	userUseCase user.UseCase
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userUseCase user.UseCase) *UserHandler {
	return &UserHandler{userUseCase: userUseCase}
}

// List returns a list of users
func (h *UserHandler) List(c echo.Context) error {
	var req request.ListUsersRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := user.ListUserInput{
		Search:    req.Search,
		Status:    req.Status,
		RoleID:    req.RoleID,
		OutletID:  req.OutletID,
		Page:      req.GetPage(),
		PerPage:   req.GetPerPage(),
		SortBy:    req.SortBy,
		SortOrder: req.GetSortOrder(),
	}

	users, total, err := h.userUseCase.List(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.List(users, input.Page, input.PerPage, total, ""))
}

// Get returns a user by ID
func (h *UserHandler) Get(c echo.Context) error {
	id := c.Param("id")

	result, err := h.userUseCase.GetByID(c.Request().Context(), id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, ""))
}

// Create creates a new user
func (h *UserHandler) Create(c echo.Context) error {
	var req request.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	input := user.CreateUserInput{
		FullName: req.FullName,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
	}

	result, err := h.userUseCase.Create(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, response.Created(result, "User created successfully"))
}

// Update updates a user
func (h *UserHandler) Update(c echo.Context) error {
	id := c.Param("id")

	var req request.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return err
	}

	input := user.UpdateUserInput{
		FullName:  req.FullName,
		Phone:     req.Phone,
		Status:    req.Status,
		AvatarURL: req.Avatar,
	}

	result, err := h.userUseCase.Update(c.Request().Context(), id, input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(result, "User updated successfully"))
}

// Delete deletes a user
func (h *UserHandler) Delete(c echo.Context) error {
	id := c.Param("id")

	if err := h.userUseCase.Delete(c.Request().Context(), id); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "User deleted successfully"))
}

// AssignRole assigns a role to a user
func (h *UserHandler) AssignRole(c echo.Context) error {
	id := c.Param("id")

	var req request.AssignRoleRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	input := user.AssignRoleInput{
		RoleID:   req.RoleID,
		OutletID: req.OutletID,
	}

	if err := h.userUseCase.AssignRole(c.Request().Context(), id, input); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Role assigned successfully"))
}

// RemoveRole removes a role from a user at an outlet
func (h *UserHandler) RemoveRole(c echo.Context) error {
	userID := c.Param("id")
	outletID := c.Param("outletId")

	if err := h.userUseCase.RemoveRole(c.Request().Context(), userID, "", &outletID); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Role removed successfully"))
}
