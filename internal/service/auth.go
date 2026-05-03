package service

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"booking/internal/model"
)

type UserRepo interface {
	Create(ctx context.Context, email, role, hash string) (*model.User, error)
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
}

const (
	AdminFixedUUID = "00000000-0000-0000-0000-000000000001"
	UserFixedUUID  = "00000000-0000-0000-0000-000000000002"
)

var ErrInvalidCredentials = errors.New("Неверный email или пароль")

type Claims struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	users     UserRepo
	jwtSecret string
}

func NewAuthService(users UserRepo, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

func (s *AuthService) DummyLogin(role string) (string, error) {
	var userID string
	switch role {
	case "admin":
		userID = AdminFixedUUID
	case "user":
		userID = UserFixedUUID
	default:
		return "", errors.New("Неизвестная роль")
	}
	return s.generateToken(userID, role)
}

func (s *AuthService) Register(ctx context.Context, email, password, role string) (*model.User, string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}

	user, err := s.users.Create(ctx, email, role, string(hash))
	if err != nil {
		return nil, "", err
	}

	token, err := s.generateToken(user.ID.String(), user.Role)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	if user == nil || user.PasswordHash == nil {
		return "", ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}
	return s.generateToken(user.ID.String(), user.Role)
}

func (s *AuthService) generateToken(userID, role string) (string, error) {
	claims := Claims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.jwtSecret))
}
