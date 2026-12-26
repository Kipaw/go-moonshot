package handler

import (
	"errors"

	"moonshot/internal/adapter/handler/request"
	"moonshot/internal/adapter/handler/response"
	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/service"
	"moonshot/lib/conv"
	validatorLib "moonshot/lib/validator"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type CategoryHandler interface {
	GetCategories(c *fiber.Ctx) error
	GetCategoryByID(c *fiber.Ctx) error
	CreateCategory(c *fiber.Ctx) error
	EditCategoryByID(c *fiber.Ctx) error
	DeleteCategory(c *fiber.Ctx) error
}

type categoryHandler struct {
	categoryService service.CategoryService
}

func categoryError(c *fiber.Ctx, err error, where string) error {
	switch {
	case errors.Is(err, service.ErrCategoryNotFound):
		return respondError(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrCategoryInUse):
		return respondError(c, fiber.StatusConflict, err.Error())
	case errors.Is(err, service.ErrCategoryTitleInvalid):
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	log.Error().Err(err).Msg(where)
	return respondError(c, fiber.StatusInternalServerError, "Terjadi kesalahan pada server")
}

func toCategoryResponse(e entity.CategoryEntity) response.SuccessCategoryResponse {
	return response.SuccessCategoryResponse{
		ID:            e.ID,
		Title:         e.Title,
		Slug:          e.Slug,
		CreatedByName: e.User.Name,
	}
}

// GetCategories godoc
// @Summary      Daftar kategori (publik)
// @Tags         Category
// @Produce      json
// @Success      200 {object} response.DefaultSuccessResponse{data=[]response.SuccessCategoryResponse}
// @Failure      500 {object} response.ErrorResponseDefault
// @Router       /categories [get]
func (h *categoryHandler) GetCategories(c *fiber.Ctx) error {
	results, err := h.categoryService.GetCategories(c.UserContext())
	if err != nil {
		return categoryError(c, err, "[HANDLER] GetCategories - 1")
	}

	data := make([]response.SuccessCategoryResponse, 0, len(results))
	for _, r := range results {
		data = append(data, toCategoryResponse(r))
	}

	return respondSuccess(c, fiber.StatusOK, "Kategori berhasil diambil", data)
}

// GetCategoryByID godoc
// @Summary      Detail kategori
// @Tags         Category
// @Security     BearerAuth
// @Produce      json
// @Param        categoryID path int true "ID kategori"
// @Success      200 {object} response.DefaultSuccessResponse{data=response.SuccessCategoryResponse}
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Router       /admin/categories/{categoryID} [get]
func (h *categoryHandler) GetCategoryByID(c *fiber.Ctx) error {
	id, err := conv.StringToInt64(c.Params("categoryID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID kategori tidak valid")
	}

	result, err := h.categoryService.GetCategoryByID(c.UserContext(), id)
	if err != nil {
		return categoryError(c, err, "[HANDLER] GetCategoryByID - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Detail kategori berhasil diambil", toCategoryResponse(*result))
}

// CreateCategory godoc
// @Summary      Buat kategori
// @Tags         Category
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body request.CategoryRequest true "Data kategori"
// @Success      201 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Router       /admin/categories [post]
func (h *categoryHandler) CreateCategory(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return respondError(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	var req request.CategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "Format request tidak valid")
	}
	if err := validatorLib.ValidateStruct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	err := h.categoryService.CreateCategory(c.UserContext(), entity.CategoryEntity{
		Title: req.Title,
		User:  entity.UserEntity{ID: userID},
	})
	if err != nil {
		return categoryError(c, err, "[HANDLER] CreateCategory - 1")
	}

	return respondSuccess(c, fiber.StatusCreated, "Kategori berhasil dibuat", nil)
}

// EditCategoryByID godoc
// @Summary      Ubah kategori
// @Tags         Category
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        categoryID path int                     true "ID kategori"
// @Param        request    body request.CategoryRequest true "Data kategori"
// @Success      200 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Router       /admin/categories/{categoryID} [put]
func (h *categoryHandler) EditCategoryByID(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return respondError(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	id, err := conv.StringToInt64(c.Params("categoryID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID kategori tidak valid")
	}

	var req request.CategoryRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "Format request tidak valid")
	}
	if err := validatorLib.ValidateStruct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	err = h.categoryService.EditCategoryByID(c.UserContext(), entity.CategoryEntity{
		ID:    id,
		Title: req.Title,
		User:  entity.UserEntity{ID: userID},
	})
	if err != nil {
		return categoryError(c, err, "[HANDLER] EditCategoryByID - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Kategori berhasil diubah", nil)
}

// DeleteCategory godoc
// @Summary      Hapus kategori
// @Tags         Category
// @Security     BearerAuth
// @Produce      json
// @Param        categoryID path int true "ID kategori"
// @Success      200 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Failure      409 {object} response.ErrorResponseDefault
// @Router       /admin/categories/{categoryID} [delete]
func (h *categoryHandler) DeleteCategory(c *fiber.Ctx) error {
	id, err := conv.StringToInt64(c.Params("categoryID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID kategori tidak valid")
	}

	if err := h.categoryService.DeleteCategory(c.UserContext(), id); err != nil {
		return categoryError(c, err, "[HANDLER] DeleteCategory - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Kategori berhasil dihapus", nil)
}

func NewCategoryHandler(categoryService service.CategoryService) CategoryHandler {
	return &categoryHandler{categoryService: categoryService}
}
