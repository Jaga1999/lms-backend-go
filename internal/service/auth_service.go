package service

import (
	"context"
	"errors"

	"github.com/Jaga1999/lms-backend/internal/domain"
	"github.com/Jaga1999/lms-backend/internal/repository"
	"github.com/Jaga1999/lms-backend/internal/util"
)

type AuthService struct {
	userRepo      repository.UserRepository
	emailService  EmailSender
	jwtSecret     string
	accessExpiry  string
	refreshExpiry string
}

func NewAuthService(userRepo repository.UserRepository, emailService EmailSender, jwtSecret, accessExpiry, refreshExpiry string) *AuthService {
	return &AuthService{
		userRepo:      userRepo,
		emailService:  emailService,
		jwtSecret:     jwtSecret,
		accessExpiry:  accessExpiry,
		refreshExpiry: refreshExpiry,
	}
}

func (s *AuthService) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	// Check if user already exists
	existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &domain.User{
		Email:    req.Email,
		Password: hashedPassword,
		Name:     req.Name,
		Role:     req.Role,
		IsActive: true,
	}

	err = s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, err
	}

	// Send welcome email asynchronously
	go s.emailService.SendAsync(context.Background(), []string{user.Email}, "Welcome to LMS", "<h1>Welcome to LMS</h1><p>Thanks for registering!</p>")

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, req *domain.LoginRequest) (*domain.LoginResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Verify password
	err = util.VerifyPassword(user.Password, req.Password)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Generate tokens
	accessToken, err := util.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, 15*60*1000000000) // 15 minutes
	if err != nil {
		return nil, err
	}

	refreshToken, err := util.GenerateToken(user.ID, user.Email, string(user.Role), s.jwtSecret, 168*60*60*1000000000) // 7 days
	if err != nil {
		return nil, err
	}

	return &domain.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         user.ToResponse(),
	}, nil
}
