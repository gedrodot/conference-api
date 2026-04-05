package service

import (
	"conference/internal/domain"
	"conference/internal/repository/postgres"
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
	userRepo  UserRepo
	jwtSecret string
}

func NewAuthService(ur UserRepo, secret string) *AuthService {
	return &AuthService{
		userRepo:  ur,
		jwtSecret: secret,
	}
}

func (s *AuthService) GenerateDummyToken(ctx context.Context, role string) (string, error) {
	var userRole postgres.UserRole
	switch role {
	case "admin":
		userRole = postgres.UserRoleAdmin
	case "user":
		userRole = postgres.UserRoleUser
	default:

		return "", domain.ErrInvalidRequest.WithError(fmt.Errorf("unsupported role: %s", role))
	}

	user, err := s.userRepo.GetUserByRole(ctx, postgres.UserRole(userRole))
	if err != nil {
		return "", err
	}

	claims := jwt.MapClaims{
		"user_id": user.ID.String(),
		"role":    string(user.Role),
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ParseToken(tokenString string) (map[string]any, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}
