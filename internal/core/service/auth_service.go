package service

import (
	"context"
	"errors"

	"moonshot/internal/adapter/repository"
	"moonshot/internal/core/domain/entity"
	"moonshot/lib/auth"
	"moonshot/lib/conv"

	"github.com/rs/zerolog/log"
)

var ErrInvalidCredentials = errors.New("email atau password salah")

type AuthService interface {
	Login(ctx context.Context, req entity.LoginRequest) (*entity.AccessToken, error)
}

type authService struct {
	authRepository repository.AuthRepository
	jwt            auth.Jwt
}

func (a *authService) Login(ctx context.Context, req entity.LoginRequest) (*entity.AccessToken, error) {
	user, err := a.authRepository.GetUserByEmail(ctx, req.Email)
	if err != nil {
		// email tidak ditemukan atau error DB: jawaban sengaja disamakan
		return nil, ErrInvalidCredentials
	}

	if !conv.CheckPasswordHash(req.Password, user.Password) {
		return nil, ErrInvalidCredentials
	}

	token, expiresAt, err := a.jwt.GenerateToken(&entity.JwtData{UserID: user.ID})
	if err != nil {
		log.Error().Err(err).Msg("[AuthService-1] Login: gagal bikin token")
		return nil, err
	}

	return &entity.AccessToken{
		AccessToken: token,
		ExpiresAt:   expiresAt,
	}, nil
}

func NewAuthService(authRepository repository.AuthRepository, jwt auth.Jwt) AuthService {
	return &authService{
		authRepository: authRepository,
		jwt:            jwt,
	}
}
