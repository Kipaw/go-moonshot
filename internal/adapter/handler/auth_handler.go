package handler

import (
	"errors"

	"moonshot/internal/adapter/handler/request"
	"moonshot/internal/adapter/handler/response"
	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/service"
	validatorLib "moonshot/lib/validator"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type AuthHandler interface {
	Login(c *fiber.Ctx) error
}

type authHandler struct {
	authService service.AuthService
}

func (a *authHandler) Login(c *fiber.Ctx) error {
	var errorResp response.ErrorResponseDefault

	req := request.LoginRequest{}
	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] Login - 1")
		errorResp.Meta.Status = false
		errorResp.Meta.Message = "Format request tidak valid"
		return c.Status(fiber.StatusBadRequest).JSON(errorResp)
	}

	if err := validatorLib.ValidateStruct(req); err != nil {
		log.Error().Err(err).Msg("[HANDLER] Login - 2")
		errorResp.Meta.Status = false
		errorResp.Meta.Message = err.Error()
		return c.Status(fiber.StatusBadRequest).JSON(errorResp)
	}

	result, err := a.authService.Login(c.UserContext(), entity.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] Login - 3")
		errorResp.Meta.Status = false

		if errors.Is(err, service.ErrInvalidCredentials) {
			errorResp.Meta.Message = err.Error()
			return c.Status(fiber.StatusUnauthorized).JSON(errorResp)
		}

		errorResp.Meta.Message = "Terjadi kesalahan pada server"
		return c.Status(fiber.StatusInternalServerError).JSON(errorResp)
	}

	resp := response.SuccessAuthResponse{}
	resp.Meta.Status = true
	resp.Meta.Message = "Login berhasil"
	resp.AccessToken = result.AccessToken
	resp.ExpiresAt = result.ExpiresAt

	return c.JSON(resp)
}

func NewAuthHandler(authService service.AuthService) AuthHandler {
	return &authHandler{authService: authService}
}
