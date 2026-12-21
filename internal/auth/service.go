package auth

import (
	"context"
	"data-import-quality/internal/domain"
	"data-import-quality/internal/dto"
	"data-import-quality/internal/repository"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
)

var (
	ErrAuthValidation     = errors.New("validation failed")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type Service struct {
	users     repository.UserRepository
	jwtSecret string
	ttl       time.Duration
}

func NewService(users repository.UserRepository, jwtSecret string, ttl time.Duration) *Service {
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &Service{users: users, jwtSecret: jwtSecret, ttl: ttl}
}

func (s *Service) Register(ctx context.Context, req dto.AuthRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		return nil, fmt.Errorf("%w: valid email is required", ErrAuthValidation)
	}
	if len(req.Password) < 6 {
		return nil, fmt.Errorf("%w: password must be at least 6 characters", ErrAuthValidation)
	}
	hash, err := HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	count, err := s.users.Count(ctx)
	if err != nil {
		return nil, err
	}
	role := "user"
	if count == 0 {
		role = "admin"
	}
	u := &domain.User{Email: email, PasswordHash: hash, Role: role}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return s.issueToken(u)
}

func (s *Service) Login(ctx context.Context, req dto.AuthRequest) (*dto.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || req.Password == "" {
		return nil, fmt.Errorf("%w: email and password are required", ErrAuthValidation)
	}
	u, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !VerifyPassword(req.Password, u.PasswordHash) {
		return nil, ErrInvalidCredentials
	}
	return s.issueToken(u)
}

func (s *Service) issueToken(u *domain.User) (*dto.AuthResponse, error) {
	exp := time.Now().Add(s.ttl)
	token, err := SignToken(s.jwtSecret, Claims{
		Sub:   u.ID,
		Email: u.Email,
		Role:  u.Role,
		Exp:   exp.Unix(),
	})
	if err != nil {
		return nil, err
	}
	var res dto.AuthResponse
	res.Token = token
	res.TokenType = "Bearer"
	res.ExpiresIn = int64(s.ttl.Seconds())
	res.User.ID = u.ID
	res.User.Email = u.Email
	res.User.Role = u.Role
	return &res, nil
}
