package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

// Claims represents JWT claims for access token
type Claims struct {
	UserID      string              `json:"user_id"`
	Email       string              `json:"email"`
	OutletID    string              `json:"outlet_id"`
	RoleID      string              `json:"role_id"`
	RoleName    string              `json:"role_name"`
	RoleLevel   int                 `json:"role_level"`
	Permissions map[string][]string `json:"permissions"`
	Menus       []string            `json:"menus"` // Allowed menus for FE
	jwt.RegisteredClaims
}

// RefreshClaims represents refresh token claims
type RefreshClaims struct {
	UserID   string `json:"user_id"`
	OutletID string `json:"outlet_id"`
	jwt.RegisteredClaims
}

// Config holds JWT configuration
type Config struct {
	SecretKey       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Issuer          string
}

// TokenPayload contains all data needed to generate tokens
type TokenPayload struct {
	UserID      string
	Email       string
	OutletID    string
	RoleID      string
	RoleName    string
	RoleLevel   int
	Permissions map[string][]string
	Menus       []string
}

// Service defines JWT service interface
type Service interface {
	GenerateAccessToken(payload TokenPayload) (string, error)
	GenerateRefreshToken(userID, outletID string) (string, error)
	ValidateAccessToken(tokenString string) (*Claims, error)
	ValidateRefreshToken(tokenString string) (*RefreshClaims, error)
}

type jwtService struct {
	config Config
}

// NewService creates a new JWT service
func NewService(config Config) Service {
	if config.AccessTokenTTL == 0 {
		config.AccessTokenTTL = 1 * time.Hour
	}
	if config.RefreshTokenTTL == 0 {
		config.RefreshTokenTTL = 7 * 24 * time.Hour
	}
	if config.Issuer == "" {
		config.Issuer = "nexora"
	}
	return &jwtService{config: config}
}

// GenerateAccessToken generates a new access token with full user context
func (s *jwtService) GenerateAccessToken(payload TokenPayload) (string, error) {
	now := time.Now()

	claims := &Claims{
		UserID:      payload.UserID,
		Email:       payload.Email,
		OutletID:    payload.OutletID,
		RoleID:      payload.RoleID,
		RoleName:    payload.RoleName,
		RoleLevel:   payload.RoleLevel,
		Permissions: payload.Permissions,
		Menus:       payload.Menus,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.config.Issuer,
			Subject:   payload.Email,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.config.AccessTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.SecretKey))
}

// GenerateRefreshToken generates a new refresh token
func (s *jwtService) GenerateRefreshToken(userID, outletID string) (string, error) {
	now := time.Now()

	claims := &RefreshClaims{
		UserID:   userID,
		OutletID: outletID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.config.Issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.config.RefreshTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.config.SecretKey))
}

// ValidateAccessToken validates an access token and returns claims
func (s *jwtService) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.config.SecretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// ValidateRefreshToken validates a refresh token and returns claims
func (s *jwtService) ValidateRefreshToken(tokenString string) (*RefreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &RefreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return []byte(s.config.SecretKey), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*RefreshClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
