package handler

import (
	"moonshot/internal/adapter/handler/response"

	"github.com/gofiber/fiber/v2"
)

func respondError(c *fiber.Ctx, status int, message string) error {
	var resp response.ErrorResponseDefault
	resp.Meta.Status = false
	resp.Meta.Message = message
	return c.Status(status).JSON(resp)
}

func respondSuccess(c *fiber.Ctx, status int, message string, data any) error {
	var resp response.DefaultSuccessResponse
	resp.Meta.Status = true
	resp.Meta.Message = message
	resp.Data = data
	return c.Status(status).JSON(resp)
}

// user_id diisi oleh middleware CheckToken
func currentUserID(c *fiber.Ctx) (int64, bool) {
	id, ok := c.Locals("user_id").(int64)
	return id, ok && id != 0
}
