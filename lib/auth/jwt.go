package auth

import (
	"errors"
	"fmt"
	"time"

	"moonshot/config"
	"moonshot/internal/core/domain/entity"

	gojwt "github.com/golang-jwt/jwt/v5"
)

type Jwt interface {
	GenerateToken(data *entity.JwtData) (string, int64, error)
	VerifyAccessToken(token string) (*entity.JwtData, error)
}

type Options struct {
	signingKey string
	issuer     string
}

func (o *Options) GenerateToken(data *entity.JwtData) (string, int64, error) {
	now := time.Now()
	expiresAt := now.Add(24 * time.Hour)

	data.RegisteredClaims = gojwt.RegisteredClaims{
		Issuer:    o.issuer,
		IssuedAt:  gojwt.NewNumericDate(now),
		NotBefore: gojwt.NewNumericDate(now),
		ExpiresAt: gojwt.NewNumericDate(expiresAt),
	}

	token := gojwt.NewWithClaims(gojwt.SigningMethodHS256, data)
	signed, err := token.SignedString([]byte(o.signingKey))
	if err != nil {
		return "", 0, err
	}

	return signed, expiresAt.Unix(), nil
}

func (o *Options) VerifyAccessToken(token string) (*entity.JwtData, error) {
	parsed, err := gojwt.ParseWithClaims(
		token,
		&entity.JwtData{},
		func(t *gojwt.Token) (any, error) {
			if _, ok := t.Method.(*gojwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metode signing tidak valid")
			}
			return []byte(o.signingKey), nil
		},
		gojwt.WithIssuer(o.issuer),
	)
	if err != nil {
		return nil, err
	}

	claims, ok := parsed.Claims.(*entity.JwtData)
	if !ok || !parsed.Valid {
		return nil, errors.New("token tidak valid")
	}

	return claims, nil
}

func NewJwt(cfg *config.Config) Jwt {
	return &Options{
		signingKey: cfg.App.JwtSecretKey,
		issuer:     cfg.App.JwtIssuer,
	}
}
