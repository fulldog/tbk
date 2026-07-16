package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"tbk/internal/config"
	"tbk/internal/model"
	"tbk/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthService struct {
	users *repository.UserRepository
	cfg   config.AuthConfig
}

type Claims struct {
	UserID uint64         `json:"user_id"`
	Role   model.UserRole `json:"role"`
	jwt.RegisteredClaims
}

func NewAuthService(users *repository.UserRepository, cfg config.AuthConfig) *AuthService {
	return &AuthService{users: users, cfg: cfg}
}

func (s *AuthService) BootstrapAdmin(ctx context.Context, admin config.AdminConfig) error {
	if strings.TrimSpace(admin.Mobile) == "" || strings.TrimSpace(admin.Password) == "" {
		return nil
	}
	if _, err := s.users.FindByMobile(ctx, admin.Mobile); err == nil {
		return nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	_, err := s.Register(ctx, admin.Mobile, admin.Nickname, admin.Password, model.UserRoleAdmin)
	return err
}

func (s *AuthService) Register(ctx context.Context, mobile, nickname, password string, role model.UserRole) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &model.User{
		Mobile:       mobile,
		Nickname:     nickname,
		PasswordHash: string(hash),
		Role:         role,
		Status:       model.UserStatusActive,
	}
	if user.Role == "" {
		user.Role = model.UserRoleMember
	}
	return user, s.users.Create(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, mobile, password string) (string, *model.User, error) {
	user, err := s.users.FindByMobile(ctx, mobile)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, err
	}
	if user.Status != model.UserStatusActive {
		return "", nil, ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}
	token, err := s.issueToken(user)
	return token, user, err
}

func (s *AuthService) ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, ErrInvalidCredentials
	}
	return claims, nil
}

func (s *AuthService) issueToken(user *model.User) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.cfg.TokenTTL())),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   user.Mobile,
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.JWTSecret))
}
