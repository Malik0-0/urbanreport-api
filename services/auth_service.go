package services

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"urbanreport-api/models"
	"urbanreport-api/repositories"
	"urbanreport-api/utils"
)

type AuthService struct {
	Users     *repositories.UserRepository
	JwtSecret string
}

func NewAuthService(u *repositories.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{Users: u, JwtSecret: jwtSecret}
}

func (s *AuthService) Register(name, email, password string) (*models.User, error) {
	// validation
	if len(password) < 8 {
		return nil, errors.New("password must be at least 8 characters")
	}
	if name == "" || email == "" {
		return nil, errors.New("name and email required")
	}
	exists, err := s.Users.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if exists != nil {
		return nil, errors.New("email already registered")
	}
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &models.User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: hash,
		Role:         models.RoleCitizen,
		CreatedAt:    time.Now(),
	}
	if err := s.Users.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *AuthService) Login(email, password string) (string, *models.User, error) {
	u, err := s.Users.GetByEmail(email)
	if err != nil {
		return "", nil, err
	}
	if u == nil {
		return "", nil, errors.New("invalid credentials")
	}
	if err := utils.CheckPasswordHash(u.PasswordHash, password); err != nil {
		return "", nil, errors.New("invalid credentials")
	}
	token, err := utils.GenerateToken(s.JwtSecret, u.ID.String(), string(u.Role), time.Hour*72)
	if err != nil {
		return "", nil, err
	}
	return token, u, nil
}
