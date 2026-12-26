package repository

import (
	"context"
	"errors"

	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/domain/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

type UserRepository interface {
	GetUserByID(ctx context.Context, id int64) (*entity.UserEntity, error)
	UpdatePassword(ctx context.Context, hashedPassword string, id int64) error
}

type userRepository struct {
	db *gorm.DB
}

func (r *userRepository) GetUserByID(ctx context.Context, id int64) (*entity.UserEntity, error) {
	var user model.User

	err := r.db.WithContext(ctx).Where("id = ?", id).First(&user).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Error().Err(err).Msg("[UserRepository-1] GetUserByID")
		}
		return nil, err
	}

	// Password (hash) ikut dibawa hanya untuk dicocokkan di service,
	// jangan pernah dimasukkan ke response
	return &entity.UserEntity{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		Password: user.Password,
	}, nil
}

func (r *userRepository) UpdatePassword(ctx context.Context, hashedPassword string, id int64) error {
	result := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id = ?", id).
		Update("password", hashedPassword)
	if result.Error != nil {
		log.Error().Err(result.Error).Msg("[UserRepository-2] UpdatePassword")
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}
