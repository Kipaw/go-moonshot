package repository

import (
	"context"

	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/domain/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error)
}

type authRepository struct {
	db *gorm.DB
}

func (r *authRepository) GetUserByEmail(ctx context.Context, email string) (*entity.UserEntity, error) {
	var user model.User

	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		log.Error().Err(err).Msg("[AuthRepository-1] GetUserByEmail")
		return nil, err
	}

	return &entity.UserEntity{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}, nil
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{db: db}
}
