package auth

import (
	"context"
	"time"

	"github.com/google/uuid"

	"appointment-booking-api/config"
	"appointment-booking-api/pkg/errors"
	"appointment-booking-api/pkg/utils"
)

type Service struct {
	repo *Repository
	cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*AuthResponse, error) {
	if _, err := s.repo.FindByEmail(ctx, req.Email); err == nil {
		return nil, errors.ErrConflict
	}
	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	role := req.Role
	if role == "" {
		role = RoleCustomer
	}
	user := &User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hash,
		Role:         role,
		IsActive:     true,
	}
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return s.issueTokens(ctx, user)
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, error) {
	user, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.ErrInvalidCredential
	}
	if !user.IsActive {
		return nil, errors.ErrForbidden
	}
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		return nil, errors.ErrInvalidCredential
	}
	return s.issueTokens(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (*AuthResponse, error) {
	rt, err := s.repo.FindRefreshToken(ctx, refreshToken)
	if err != nil || time.Now().After(rt.ExpiresAt) {
		return nil, errors.ErrUnauthorized
	}
	user, err := s.repo.FindByID(ctx, rt.UserID)
	if err != nil {
		return nil, errors.ErrUnauthorized
	}
	_ = s.repo.RevokeRefreshToken(ctx, refreshToken)
	return s.issueTokens(ctx, user)
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	return s.repo.RevokeRefreshToken(ctx, refreshToken)
}

func (s *Service) Me(ctx context.Context, userID uuid.UUID) (*User, error) {
	return s.repo.FindByID(ctx, userID)
}

func (s *Service) issueTokens(ctx context.Context, user *User) (*AuthResponse, error) {
	accessToken, err := utils.GenerateToken(user.ID, user.Role, s.cfg.JWTAccessSecret, s.cfg.JWTAccessExpiry)
	if err != nil {
		return nil, err
	}
	refreshToken, err := utils.GenerateToken(user.ID, user.Role, s.cfg.JWTRefreshSecret, s.cfg.JWTRefreshExpiry)
	if err != nil {
		return nil, err
	}
	rt := &RefreshToken{
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.cfg.JWTRefreshExpiry),
	}
	if err := s.repo.SaveRefreshToken(ctx, rt); err != nil {
		return nil, err
	}
	return &AuthResponse{User: *user, AccessToken: accessToken, RefreshToken: refreshToken}, nil
}