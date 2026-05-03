package service

import (
	"context"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"booking/internal/model"
	"booking/internal/repository"
)

const testSecret = "secret_key"

type mockRepo struct {
	user *model.User
	err  error
}

func (m *mockRepo) Create(_ context.Context, _, _, _ string) (*model.User, error) {
	return m.user, m.err
}

func (m *mockRepo) GetUserByEmail(_ context.Context, _ string) (*model.User, error) {
	return m.user, m.err
}

func parseClaims(t *testing.T, token string) *Claims {
	t.Helper()
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(token, claims, func(_ *jwt.Token) (any, error) {
		return []byte(testSecret), nil
	})
	require.NoError(t, err)
	return claims
}

func TestDummyLogin_AdminUUID(t *testing.T) {
	svc := NewAuthService(&mockRepo{}, testSecret)

	token, err := svc.DummyLogin("admin")
	require.NoError(t, err)

	claims := parseClaims(t, token)
	assert.Equal(t, AdminFixedUUID, claims.UserID)
	assert.Equal(t, "admin", claims.Role)
}

func TestDummyLogin_UserUUID(t *testing.T) {
	svc := NewAuthService(&mockRepo{}, testSecret)

	token, err := svc.DummyLogin("user")
	require.NoError(t, err)

	claims := parseClaims(t, token)
	assert.Equal(t, UserFixedUUID, claims.UserID)
	assert.Equal(t, "user", claims.Role)
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	svc := NewAuthService(&mockRepo{}, testSecret)

	_, err := svc.DummyLogin("invalid")
	assert.Error(t, err)
}

func TestRegister_Success(t *testing.T) {
	id := uuid.New()
	repo := &mockRepo{user: &model.User{ID: id, Email: "u@test.com", Role: "user"}}
	svc := NewAuthService(repo, testSecret)

	user, token, err := svc.Register(context.Background(), "u@test.com", "12345678", "user")
	require.NoError(t, err)
	assert.Equal(t, "u@test.com", user.Email)
	assert.NotEmpty(t, token)
}

func TestRegister_EmailTaken(t *testing.T) {
	repo := &mockRepo{err: repository.ErrEmailTaken}
	svc := NewAuthService(repo, testSecret)

	_, _, err := svc.Register(context.Background(), "taken@test.com", "12345678", "user")
	assert.ErrorIs(t, err, repository.ErrEmailTaken)
}

func TestLogin_Success(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	hashStr := string(hash)
	repo := &mockRepo{user: &model.User{ID: uuid.New(), Role: "user", PasswordHash: &hashStr}}
	svc := NewAuthService(repo, testSecret)

	token, err := svc.Login(context.Background(), "u@test.com", "correct")
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestLogin_WrongPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	hashStr := string(hash)
	repo := &mockRepo{user: &model.User{ID: uuid.New(), PasswordHash: &hashStr}}
	svc := NewAuthService(repo, testSecret)

	_, err := svc.Login(context.Background(), "u@test.com", "wrong")
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestLogin_UserNotFound(t *testing.T) {
	svc := NewAuthService(&mockRepo{user: nil}, testSecret)

	_, err := svc.Login(context.Background(), "nobody@test.com", "12345678")
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}
