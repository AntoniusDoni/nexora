package auth

import "github.com/your-org/nexora/internal/domain/entity"

// LoginInput represents login request data
type LoginInput struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	OutletID  string `json:"outlet_id" validate:"omitempty"`
	IPAddress string `json:"-"`
	UserAgent string `json:"-"`
}

// RoleInfo contains basic role information for response
type RoleInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Level int    `json:"level"`
}

// OutletInfo contains basic outlet information for response
type OutletInfo struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Code string `json:"code,omitempty"`
}

// LoginOutput represents login response data
type LoginOutput struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	User         *entity.User `json:"user"`
	Role         RoleInfo     `json:"role"`
	Outlet       OutletInfo   `json:"outlet"`
	Menus        []string     `json:"menus"` // Allowed menu items for FE
}

// TokenOutput represents token refresh response
type TokenOutput struct {
	AccessToken string   `json:"access_token"`
	TokenType   string   `json:"token_type"`
	ExpiresIn   int      `json:"expires_in"`
	Menus       []string `json:"menus,omitempty"`
}
