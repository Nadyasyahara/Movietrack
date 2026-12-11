package service

import (
	"context"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"movietrack/internal/middleware"
	"movietrack/internal/model"
	"movietrack/internal/repository"
)

// AuthService handles user registration, authentication, and profile management.
type AuthService struct {
	users repository.UserRepository
	jwt   *middleware.JWTManager
}

// NewAuthService creates a new AuthService.
func NewAuthService(users repository.UserRepository, jwt *middleware.JWTManager) *AuthService {
	return &AuthService{users: users, jwt: jwt}
}

// Register creates a new user account with a hashed password and returns a JWT token.
func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if len(username) < 3 || len(username) > 50 {
		return nil, model.BadRequestError("username must be between 3 and 50 characters")
	}
	if !isValidEmail(email) {
		return nil, model.BadRequestError("valid email address is required")
	}
	if len(req.Password) < 6 {
		return nil, model.BadRequestError("password must be at least 6 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
	}
	if err := s.users.Create(ctx, user); err != nil {
		return nil, err
	}

	token, err := s.jwt.Generate(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{Token: token, User: *user}, nil
}

// Login authenticates user credentials and issues a signed JWT token.
func (s *AuthService) Login(ctx context.Context, req model.LoginRequest) (*model.AuthResponse, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !isValidEmail(email) || req.Password == "" {
		return nil, model.BadRequestError("email and password are required")
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		return nil, model.UnauthorizedError("invalid email or password")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, model.UnauthorizedError("invalid email or password")
	}

	token, err := s.jwt.Generate(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.AuthResponse{Token: token, User: *user}, nil
}

// GetProfile retrieves the currently authenticated user's profile.
func (s *AuthService) GetProfile(ctx context.Context, userID int64) (*model.User, error) {
	return s.users.GetByID(ctx, userID)
}

// UpdateProfile updates the authenticated user's username and email.
func (s *AuthService) UpdateProfile(ctx context.Context, userID int64, req model.UpdateProfileRequest) (*model.User, error) {
	username := strings.TrimSpace(req.Username)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if len(username) < 3 || len(username) > 50 {
		return nil, model.BadRequestError("username must be between 3 and 50 characters")
	}
	if !isValidEmail(email) {
		return nil, model.BadRequestError("valid email address is required")
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	user.Username = username
	user.Email = email
	if err := s.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func isValidEmail(email string) bool {
	if email == "" || len(email) > 100 {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
