package service

import (
	"context"
	"testing"

	"conference/internal/repository/postgres"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestUserService_GenerateDummyToken_Success(t *testing.T) {
	mockUserRepo := new(MockUserRepo)
	s := NewAuthService(mockUserRepo, "secret")

	mockUserRepo.On("GetUserByRole", mock.Anything, postgres.UserRoleAdmin).
		Return(postgres.GetUserByRoleRow{ID: [16]byte{1}, Role: postgres.UserRoleAdmin}, nil)

	token, err := s.GenerateDummyToken(context.Background(), "admin")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	mockUserRepo.On("GetUserByRole", mock.Anything, postgres.UserRoleUser).
		Return(postgres.GetUserByRoleRow{ID: [16]byte{2}, Role: postgres.UserRoleUser}, nil)

	token, err = s.GenerateDummyToken(context.Background(), "user")
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestUserService_GenerateDummyToken_InvalidRole(t *testing.T) {
	s := NewAuthService(nil, "secret")
	_, err := s.GenerateDummyToken(context.Background(), "hacker")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported role")
}
