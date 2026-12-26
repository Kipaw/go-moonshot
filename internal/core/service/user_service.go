package service

import (
	"context"
	"errors"

	"moonshot/internal/adapter/repository"
	"moonshot/internal/core/domain/entity"
	"moonshot/lib/conv"

	"gorm.io/gorm"
)

var (
	ErrUserNotFound         = errors.New("user tidak ditemukan")
	ErrCurrentPasswordWrong = errors.New("password lama salah")
)

type UserService interface {
	GetUserByID(ctx context.Context, id int64) (*entity.UserEntity, error)
	UpdatePassword(ctx context.Context, id int64, currentPassword, newPassword string) error
}

type userService struct {
	userRepository repository.UserRepository
}

func mapUserErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	return err
}

func (s *userService) GetUserByID(ctx context.Context, id int64) (*entity.UserEntity, error) {
	user, err := s.userRepository.GetUserByID(ctx, id)
	if err != nil {
		return nil, mapUserErr(err)
	}
	return user, nil
}

func (s *userService) UpdatePassword(ctx context.Context, id int64, currentPassword, newPassword string) error {
	user, err := s.userRepository.GetUserByID(ctx, id)
	if err != nil {
		return mapUserErr(err)
	}

	if !conv.CheckPasswordHash(currentPassword, user.Password) {
		return ErrCurrentPasswordWrong
	}

	hash, err := conv.HashPassword(newPassword)
	if err != nil {
		return err
	}

	return mapUserErr(s.userRepository.UpdatePassword(ctx, hash, id))
}

func NewUserService(userRepository repository.UserRepository) UserService {
	return &userService{userRepository: userRepository}
}
