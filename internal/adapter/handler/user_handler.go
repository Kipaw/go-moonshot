package handler

import (
	"errors"

	"moonshot/internal/adapter/handler/request"
	"moonshot/internal/adapter/handler/response"
	"moonshot/internal/core/service"
	validatorLib "moonshot/lib/validator"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type UserHandler interface {
	GetProfile(c *fiber.Ctx) error
	UpdatePassword(c *fiber.Ctx) error
}

type userHandler struct {
	userService service.UserService
}

func userError(c *fiber.Ctx, err error, where string) error {
	switch {
	case errors.Is(err, service.ErrUserNotFound):
		return respondError(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrCurrentPasswordWrong):
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	log.Error().Err(err).Msg(where)
	return respondError(c, fiber.StatusInternalServerError, "Terjadi kesalahan pada server")
}

func (h *userHandler) GetProfile(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return respondError(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	user, err := h.userService.GetUserByID(c.UserContext(), userID)
	if err != nil {
		return userError(c, err, "[HANDLER] GetProfile - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Profil berhasil diambil", response.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	})
}

func (h *userHandler) UpdatePassword(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return respondError(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	var req request.UpdatePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "Format request tidak valid")
	}
	if err := validatorLib.ValidateStruct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	err := h.userService.UpdatePassword(c.UserContext(), userID, req.CurrentPassword, req.NewPassword)
	if err != nil {
		return userError(c, err, "[HANDLER] UpdatePassword - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Password berhasil diubah", nil)
}

func NewUserHandler(userService service.UserService) UserHandler {
	return &userHandler{userService: userService}
}
