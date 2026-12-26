package middleware

import (
	"strings"

	"moonshot/config"
	"moonshot/internal/adapter/handler/response"
	"moonshot/lib/auth"

	"github.com/gofiber/fiber/v2"
)

type Middleware interface {
	CheckToken() fiber.Handler
}

type Options struct {
	authJwt auth.Jwt
}

// CheckToken implements [Middleware].
func (o *Options) CheckToken() fiber.Handler {
	return func(c *fiber.Ctx) error {
		var errorResponse response.ErrorResponseDefault

		authHeader := c.Get("Authorization")
		if authHeader == "" {
			errorResponse.Meta.Status = false
			errorResponse.Meta.Message = "Missing Authorization header"
			return c.Status(fiber.StatusUnauthorized).JSON(errorResponse)
		}

		// format header: "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			errorResponse.Meta.Status = false
			errorResponse.Meta.Message = "Invalid Authorization format"
			return c.Status(fiber.StatusUnauthorized).JSON(errorResponse)
		}

		claims, err := o.authJwt.VerifyAccessToken(parts[1])
		if err != nil {
			errorResponse.Meta.Status = false
			errorResponse.Meta.Message = "Invalid or expired token"
			return c.Status(fiber.StatusUnauthorized).JSON(errorResponse)
		}

		// simpan di context, bisa diambil handler berikutnya
		c.Locals("user_id", claims.UserID)

		return c.Next()
	}
}

func NewMiddleware(cfg *config.Config) Middleware {
	opt := new(Options)
	opt.authJwt = auth.NewJwt(cfg)

	return opt
}
