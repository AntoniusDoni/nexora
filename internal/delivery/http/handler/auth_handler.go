package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/your-org/nexora/internal/delivery/http/request"
	"github.com/your-org/nexora/internal/delivery/http/response"
	"github.com/your-org/nexora/internal/usecase/auth"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authUseCase auth.UseCase
}

// NewAuthHandler creates a new AuthHandler
func NewAuthHandler(authUseCase auth.UseCase) *AuthHandler {
	return &AuthHandler{
		authUseCase: authUseCase,
	}
}

// Login handles user login
// @Summary User login
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.LoginRequest true "Login credentials"
// @Success 200 {object} response.Response{data=response.LoginResponse}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /v1/auth/login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	var req request.LoginRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	input := auth.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		IPAddress: c.RealIP(),
		UserAgent: c.Request().UserAgent(),
	}

	result, err := h.authUseCase.Login(c.Request().Context(), input)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(response.LoginResponse{
		User: response.UserBrief{
			ID:       result.User.ID,
			FullName: result.User.FullName,
			Email:    result.User.Email,
			Avatar:   result.User.AvatarURL,
		},
		Tokens: response.AuthTokens{
			AccessToken:  result.AccessToken,
			RefreshToken: result.RefreshToken,
			TokenType:    result.TokenType,
			ExpiresIn:    int64(result.ExpiresIn),
		},
	}, "Login successful"))
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body request.RefreshTokenRequest true "Refresh token"
// @Success 200 {object} response.Response{data=response.AuthTokens}
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(c echo.Context) error {
	var req request.RefreshTokenRequest
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := c.Validate(&req); err != nil {
		return err
	}

	result, err := h.authUseCase.RefreshToken(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(response.AuthTokens{
		AccessToken: result.AccessToken,
		TokenType:   result.TokenType,
		ExpiresIn:   int64(result.ExpiresIn),
	}, "Token refreshed"))
}

// Logout handles user logout.
// @Summary User logout
// @Tags Auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response
// @Router /v1/auth/logout [post]
func (h *AuthHandler) Logout(c echo.Context) error {
	userID, ok := c.Get("user_id").(string)
	if !ok {
		return echo.NewHTTPError(http.StatusUnauthorized, "Invalid user context")
	}
	accessToken := c.Request().Header.Get("Authorization")

	if err := h.authUseCase.Logout(c.Request().Context(), userID, accessToken); err != nil {
		return err
	}

	return c.JSON(http.StatusOK, response.Success(nil, "Logged out successfully"))
}
