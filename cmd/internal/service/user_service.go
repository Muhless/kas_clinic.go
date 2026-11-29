package service

import (
	"context"
	"errors"
	"kas_clinic/cmd/internal/domain"
	"kas_clinic/cmd/internal/dto"
	"kas_clinic/cmd/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var errEmailTaken = errors.New("email already registered")

type UserService interface {
	Register(ctx context.Context, req dto.CreateUserRequest) (*dto.CreateUserRequest, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) userService {
	return &userService{repo: repo}
}

func (service *userService) Register(ctx context.Context, req dto.CreateUserRequest) (*dto.CreateUserRequest, error) {
	if _, err := service.repo.FindByEmail(ctx, req.Email); err == nil {
		return nil, errEmailTaken
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u := &domain.User{Name: req.Name, Email: req.Email, Password: string(hash), Role: "user"}
	if err := service.repo.Create(ctx, u); err != nil {
		return nil, err
	}

	return &dto.CreateUserRequest{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role, CreatedAt: u.CreatedAt}, nil
}
