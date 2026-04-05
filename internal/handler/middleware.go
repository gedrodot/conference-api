package handler

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"conference/internal/domain"

	"github.com/google/uuid"
)

type ctxKey string
const (
	UserIDKey ctxKey = "user_id"
	RoleKey   ctxKey = "role"
)
func (h *Handler) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			HandleError(w, domain.ErrUnauthorized.WithError(fmt.Errorf("authorization header is required")))
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			HandleError(w, domain.ErrUnauthorized.WithError(fmt.Errorf("invalid auth format")))
			return
		}
		tokenString := parts[1]
		claims, err := h.authService.ParseToken(tokenString)
		if err != nil {
			HandleError(w, domain.ErrUnauthorized.WithError(err))
			return
		}
		userID, okID := claims["user_id"].(string)
		role, okRole := claims["role"].(string)
		if !okID || !okRole {
			HandleError(w, domain.ErrUnauthorized.WithError(fmt.Errorf("token missing user data")))
			return
		}
		ctx := r.Context()
		ctx = context.WithValue(ctx, UserIDKey, userID)
		ctx = context.WithValue(ctx, RoleKey, role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
func GetUserID(ctx context.Context) (uuid.UUID, error) {
	id, ok := ctx.Value(UserIDKey).(string)
	if !ok {
		return uuid.UUID{}, fmt.Errorf("user_id not found in context")
	}
	return uuid.Parse(id)
}
func GetUserRole(ctx context.Context) (string, error) {
	role, ok := ctx.Value(RoleKey).(string)
	if !ok {
		return "", fmt.Errorf("role not found in context")
	}
	return role, nil
}
func (h *Handler) AdminOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, err := GetUserRole(r.Context())
		if err != nil || role != "admin" {
			HandleError(w, domain.ErrForbidden.WithError(fmt.Errorf("admin role required")))
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (h *Handler) UserOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, err := GetUserRole(r.Context())
		if err != nil || role != "user" {
			HandleError(w, domain.ErrForbidden.WithError(fmt.Errorf("user role required")))
			return
		}
		next.ServeHTTP(w, r)
	})
}