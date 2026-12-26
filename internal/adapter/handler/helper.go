package handler

import (
	"moonshot/internal/adapter/handler/response"
	"moonshot/internal/core/domain/entity"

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

func respondPaginated(c *fiber.Ctx, message string, data any, p *entity.Page) error {
	var resp response.DefaultSuccessResponse
	resp.Meta.Status = true
	resp.Meta.Message = message
	resp.Data = data
	resp.Pagination = &response.PaginationResponse{
		TotalRecords: p.TotalData,
		Page:         p.Page,
		PerPage:      p.PerPage,
		TotalPages:   p.TotalPages,
	}
	return c.Status(fiber.StatusOK).JSON(resp)
}
