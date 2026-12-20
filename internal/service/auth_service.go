package service

import (
	"context"
	"sync"
	"time"

	"github.com/DrummDaddy/document-server/internal/domain"
	"github.com/DrummDaddy/document-server/internal/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo   repository.UserRepository
	adminToken string
	sessions   sync.Map
}

func NewAuthService(userRepo repository.UserRepository, adminToken string) *AuthService {
	return &AuthService{userRepo: userRepo, adminToken: adminToken}
}

func (s *AuthService) Register(ctx context.Context, adminToken, login, pswd string) error {
	if adminToken != s.adminToken {
		return domain.NewForbidden("invalid admin token")
	}

	if err := domain.ValidateLogin(login); err != nil {
		return domain.NewBadRequest(err.Error())
	}
	if err := domain.ValidatePassword(pswd); err != nil {
		return domain.NewBadRequest(err.Error())
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pswd), bcrypt.DefaultCost)
	if err != nil {
		return domain.NewInternal(err)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Login:        login,
		PasswordHash: hash,
		CreatedAt:    time.Now(),
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return err
	}
	return nil
}

func (s *AuthService) Login(ctx context.Context, login, pswd string) (string, error) {
	user, err := s.userRepo.FindByLogin(ctx, login)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(pswd)); err != nil {
		return "", domain.NewUnauthorized("invalid login or password")
	}

	token := uuid.New().String()
	s.sessions.Store(token, login)
	return token, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	if _, ok := s.sessions.LoadAndDelete(token); !ok {
		return domain.NewUnauthorized("invalid or expired token")
	}
	return nil
}

func (s *AuthService) ValidateToken(ctx context.Context, token string) (string, error) {
	login, ok := s.sessions.Load(token)
	if !ok {
		return "", domain.NewUnauthorized("invalid or expired token")
	}
	return login.(string), nil
}
