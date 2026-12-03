package service

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"game-console-rental/internal/auth"
	"game-console-rental/internal/domain"
)

type AuthService struct {
	userRepo   domain.UserRepository
	jwtManager *auth.JWTManager
}

func NewAuthService(
	userRepo domain.UserRepository,
	jwtManager *auth.JWTManager,
) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	name string,
	email string,
	password string,
) (*domain.User, error) {

	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	// Validate normalized name and password
	if utf8.RuneCountInString(name) < 3 ||
		utf8.RuneCountInString(name) > 100 ||
		email == "" ||
		len(password) < 8 ||
		len(password) > 72 {
		return nil, domain.ErrInvalidUserInput
	}

	// Check existing email
	_, err := s.userRepo.FindByEmail(ctx, email)

	if err == nil {
		return nil, domain.ErrEmailAlreadyExists
	}

	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, err
	}

	// Hash password
	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return nil, err
	}

	// Create customer entity
	user := &domain.User{
		Name:          name,
		Email:         email,
		Password:      hashedPassword,
		Role:          domain.RoleCustomer,
		DepositAmount: 0,
	}

	// Save customer
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (*domain.User, string, int64, error) {

	email = strings.ToLower(strings.TrimSpace(email))

	// Validate input
	if email == "" || password == "" {
		return nil, "", 0, domain.ErrInvalidUserInput
	}

	if len(password) > 72 {
		return nil, "", 0, domain.ErrInvalidCredentials
	}

	// Find user by email
	user, err := s.userRepo.FindByEmail(ctx, email)

	if errors.Is(err, domain.ErrUserNotFound) {
		return nil, "", 0, domain.ErrInvalidCredentials
	}

	if err != nil {
		return nil, "", 0, err
	}

	// Verify password
	if !auth.ComparePassword(user.Password, password) {
		return nil, "", 0, domain.ErrInvalidCredentials
	}

	// Generate access token
	token, err := s.jwtManager.GenerateToken(
		user.ID,
		user.Role,
	)

	if err != nil {
		return nil, "", 0, err
	}

	return user, token, s.jwtManager.ExpiresIn(), nil
}
