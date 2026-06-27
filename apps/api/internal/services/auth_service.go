package services

import (
	"time"

	"github.com/ASPCODES/ObservAI/apps/api/internal/auth"
	"github.com/ASPCODES/ObservAI/apps/api/internal/config"
	"github.com/ASPCODES/ObservAI/apps/api/internal/errors"
	"github.com/ASPCODES/ObservAI/apps/api/internal/models"
	"github.com/ASPCODES/ObservAI/apps/api/internal/repositories"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Signup(name, email, password string) error
	Login(email, password string) (string, string, error)
	RefreshToken(token string) (string, string, error)
	Logout(token string) error
	ChangePassword(userID uuid.UUID, oldPassword, newPassword string) error
	GetCurrentUser(userID uuid.UUID) (*models.User, error)
}

type authService struct {
	userRepo  repositories.UserRepository
	tokenRepo repositories.RefreshTokenRepository
	cfg       *config.Config
}

func NewAuthService(ur repositories.UserRepository, tr repositories.RefreshTokenRepository, cfg *config.Config) AuthService {
	return &authService{ur, tr, cfg}
}

func (s *authService) Signup(name, email, password string) error {
	_, err := s.userRepo.GetByEmail(email)
	if err == nil {
		return errors.ErrEmailAlreadyExists
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &models.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hash),
	}
	return s.userRepo.Create(user)
}

func (s *authService) Login(email, password string) (string, string, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", "", errors.ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", errors.ErrInvalidCredentials
	}

	accessToken, _ := auth.GenerateToken(user.ID, s.cfg.JWTSecret)
	refreshToken := uuid.New().String()

	rt := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.tokenRepo.Create(rt); err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *authService) RefreshToken(token string) (string, string, error) {
	rt, err := s.tokenRepo.GetByToken(token)
	if err != nil || rt.ExpiresAt.Before(time.Now()) {
		return "", "", errors.ErrInvalidToken
	}

	accessToken, _ := auth.GenerateToken(rt.ID, s.cfg.JWTSecret)
	newRefreshToken := uuid.New().String()

	newRt := &models.RefreshToken{
		ID:        uuid.New(),
		UserID:    rt.UserID,
		Token:     newRefreshToken,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	s.tokenRepo.Revoke(token)
	s.tokenRepo.Create(newRt)

	return accessToken, newRefreshToken, nil
}

func (s *authService) Logout(token string) error {
	return s.tokenRepo.Revoke(token)
}

func (s *authService) GetCurrentUser(userID uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(userID)
}

func (s *authService) ChangePassword(userID uuid.UUID, oldPassword, newPassword string) error {
	user, _ := s.userRepo.GetByID(userID)
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.ErrInvalidCredentials
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	user.PasswordHash = string(hash)
	return s.userRepo.Update(user)
}
