package entity

import "github.com/golang-jwt/jwt/v5"

type JwtData struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}
