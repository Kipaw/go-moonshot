package handler

import (
	"errors"
	"strconv"
	"strings"

	"moonshot/internal/adapter/handler/request"
	"moonshot/internal/adapter/handler/response"
	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/service"
	"moonshot/lib/conv"
	validatorLib "moonshot/lib/validator"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type ContentHandler interface {
	// admin
	GetContents(c *fiber.Ctx) error
	GetContentByID(c *fiber.Ctx) error
	CreateContent(c *fiber.Ctx) error
	UpdateContent(c *fiber.Ctx) error
	DeleteContent(c *fiber.Ctx) error
	UploadImageR2(c *fiber.Ctx) error

	// publik
	GetPublishedContents(c *fiber.Ctx) error
	GetPublishedContentDetail(c *fiber.Ctx) error
}

type contentHandler struct {
	contentService service.ContentService
}

func contentError(c *fiber.Ctx, err error, where string) error {
	switch {
	case errors.Is(err, service.ErrContentNotFound):
		return respondError(c, fiber.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrContentCategoryNotFound),
		errors.Is(err, service.ErrContentStatusInvalid),
		errors.Is(err, service.ErrContentPageOutOfRange),
		errors.Is(err, service.ErrImageTypeInvalid):
		return respondError(c, fiber.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrImageTooLarge):
		return respondError(c, fiber.StatusRequestEntityTooLarge, err.Error())
	}

	log.Error().Err(err).Msg(where)
	return respondError(c, fiber.StatusInternalServerError, "Terjadi kesalahan pada server")
}

func toContentResponse(e entity.ContentEntity) response.ContentResponse {
	return response.ContentResponse{
		ID:           e.ID,
		Title:        e.Title,
		Excerpt:      e.Excerpt,
		Description:  e.Description,
		Image:        e.Image,
		Tags:         e.Tags,
		Status:       e.Status,
		CategoryID:   e.CategoryID,
		CategoryName: e.Category.Title,
		CreatedByID:  e.CreatedByID,
		Author:       e.User.Name,
		CreatedAt:    e.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

func parseTags(raw string) []string {
	tags := []string{}
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

func queryInt(c *fiber.Ctx, key string, def int) (int, error) {
	v := c.Query(key)
	if v == "" {
		return def, nil
	}
	return strconv.Atoi(v)
}

func buildContentQuery(c *fiber.Ctx) (entity.QueryString, error) {
	page, err := queryInt(c, "page", 1)
	if err != nil {
		return entity.QueryString{}, errors.New("page tidak valid")
	}
	limit, err := queryInt(c, "limit", 10)
	if err != nil {
		return entity.QueryString{}, errors.New("limit tidak valid")
	}
	categoryID, err := queryInt(c, "categoryID", 0)
	if err != nil {
		return entity.QueryString{}, errors.New("categoryID tidak valid")
	}

	return entity.QueryString{
		Page:       page,
		Limit:      limit,
		OrderBy:    c.Query("orderBy", "created_at"),
		OrderType:  c.Query("orderType", "desc"),
		Search:     c.Query("search"),
		CategoryID: int64(categoryID),
	}, nil
}

func (h *contentHandler) listContents(c *fiber.Ctx, query entity.QueryString, where string) error {
	results, page, err := h.contentService.GetContents(c.UserContext(), query)
	if err != nil {
		return contentError(c, err, where)
	}

	data := make([]response.ContentResponse, 0, len(results))
	for _, r := range results {
		data = append(data, toContentResponse(r))
	}

	return respondPaginated(c, "Artikel berhasil diambil", data, page)
}

// GetContents godoc
// @Summary      Daftar artikel (admin, semua status)
// @Tags         Content
// @Security     BearerAuth
// @Produce      json
// @Param        page       query int    false "Halaman"            default(1)
// @Param        limit      query int    false "Jumlah per halaman" default(10)
// @Param        search     query string false "Kata kunci"
// @Param        categoryID query int    false "Filter kategori"
// @Param        status     query string false "draft | published"
// @Param        orderBy    query string false "created_at | updated_at | title"
// @Param        orderType  query string false "asc | desc"
// @Success      200 {object} response.DefaultSuccessResponse{data=[]response.ContentResponse}
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Router       /admin/contents [get]
func (h *contentHandler) GetContents(c *fiber.Ctx) error {
	query, err := buildContentQuery(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}
	query.Status = c.Query("status")

	return h.listContents(c, query, "[HANDLER] GetContents - 1")
}

// GetPublishedContents godoc
// @Summary      Daftar artikel publik (hanya published)
// @Tags         Content
// @Produce      json
// @Param        page       query int    false "Halaman"            default(1)
// @Param        limit      query int    false "Jumlah per halaman" default(10)
// @Param        search     query string false "Kata kunci"
// @Param        categoryID query int    false "Filter kategori"
// @Param        orderBy    query string false "created_at | updated_at | title"
// @Param        orderType  query string false "asc | desc"
// @Success      200 {object} response.DefaultSuccessResponse{data=[]response.ContentResponse}
// @Failure      400 {object} response.ErrorResponseDefault
// @Router       /contents [get]
func (h *contentHandler) GetPublishedContents(c *fiber.Ctx) error {
	query, err := buildContentQuery(c)
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}
	query.Status = entity.StatusPublished

	return h.listContents(c, query, "[HANDLER] GetPublishedContents - 1")
}

// GetContentByID godoc
// @Summary      Detail artikel (admin, semua status)
// @Tags         Content
// @Security     BearerAuth
// @Produce      json
// @Param        contentID path int true "ID artikel"
// @Success      200 {object} response.DefaultSuccessResponse{data=response.ContentResponse}
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Router       /admin/contents/{contentID} [get]
func (h *contentHandler) GetContentByID(c *fiber.Ctx) error {
	id, err := conv.StringToInt64(c.Params("contentID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID artikel tidak valid")
	}

	result, err := h.contentService.GetContentByID(c.UserContext(), id)
	if err != nil {
		return contentError(c, err, "[HANDLER] GetContentByID - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Detail artikel berhasil diambil", toContentResponse(*result))
}

// GetPublishedContentDetail godoc
// @Summary      Detail artikel publik (draft dianggap tidak ada)
// @Tags         Content
// @Produce      json
// @Param        contentID path int true "ID artikel"
// @Success      200 {object} response.DefaultSuccessResponse{data=response.ContentResponse}
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Router       /contents/{contentID} [get]
func (h *contentHandler) GetPublishedContentDetail(c *fiber.Ctx) error {
	id, err := conv.StringToInt64(c.Params("contentID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID artikel tidak valid")
	}

	result, err := h.contentService.GetPublishedContentByID(c.UserContext(), id)
	if err != nil {
		return contentError(c, err, "[HANDLER] GetPublishedContentDetail - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Detail artikel berhasil diambil", toContentResponse(*result))
}

// CreateContent godoc
// @Summary      Buat artikel
// @Tags         Content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body request.ContentRequest true "Data artikel"
// @Success      201 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Router       /admin/contents [post]
func (h *contentHandler) CreateContent(c *fiber.Ctx) error {
	userID, ok := currentUserID(c)
	if !ok {
		return respondError(c, fiber.StatusUnauthorized, "Unauthorized")
	}

	var req request.ContentRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "Format request tidak valid")
	}
	if err := validatorLib.ValidateStruct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	err := h.contentService.CreateContent(c.UserContext(), entity.ContentEntity{
		Title:       req.Title,
		Excerpt:     req.Excerpt,
		Description: req.Description,
		Image:       req.Image,
		Tags:        parseTags(req.Tags),
		Status:      req.Status,
		CategoryID:  req.CategoryID,
		CreatedByID: userID,
	})
	if err != nil {
		return contentError(c, err, "[HANDLER] CreateContent - 1")
	}

	return respondSuccess(c, fiber.StatusCreated, "Artikel berhasil dibuat", nil)
}

// UpdateContent godoc
// @Summary      Ubah artikel
// @Tags         Content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        contentID path int                    true "ID artikel"
// @Param        request   body request.ContentRequest true "Data artikel"
// @Success      200 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Router       /admin/contents/{contentID} [put]
func (h *contentHandler) UpdateContent(c *fiber.Ctx) error {
	id, err := conv.StringToInt64(c.Params("contentID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID artikel tidak valid")
	}

	var req request.ContentRequest
	if err := c.BodyParser(&req); err != nil {
		return respondError(c, fiber.StatusBadRequest, "Format request tidak valid")
	}
	if err := validatorLib.ValidateStruct(req); err != nil {
		return respondError(c, fiber.StatusBadRequest, err.Error())
	}

	err = h.contentService.UpdateContent(c.UserContext(), entity.ContentEntity{
		ID:          id,
		Title:       req.Title,
		Excerpt:     req.Excerpt,
		Description: req.Description,
		Image:       req.Image,
		Tags:        parseTags(req.Tags),
		Status:      req.Status,
		CategoryID:  req.CategoryID,
	})
	if err != nil {
		return contentError(c, err, "[HANDLER] UpdateContent - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Artikel berhasil diubah", nil)
}

// DeleteContent godoc
// @Summary      Hapus artikel
// @Tags         Content
// @Security     BearerAuth
// @Produce      json
// @Param        contentID path int true "ID artikel"
// @Success      200 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      404 {object} response.ErrorResponseDefault
// @Router       /admin/contents/{contentID} [delete]
func (h *contentHandler) DeleteContent(c *fiber.Ctx) error {
	id, err := conv.StringToInt64(c.Params("contentID"))
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "ID artikel tidak valid")
	}

	if err := h.contentService.DeleteContent(c.UserContext(), id); err != nil {
		return contentError(c, err, "[HANDLER] DeleteContent - 1")
	}

	return respondSuccess(c, fiber.StatusOK, "Artikel berhasil dihapus", nil)
}

// UploadImageR2 godoc
// @Summary      Upload gambar ke R2
// @Description  Mengembalikan URL publik gambar, yang kemudian dipakai di field image artikel
// @Tags         Content
// @Security     BearerAuth
// @Accept       mpfd
// @Produce      json
// @Param        image formData file true "File gambar (jpg, png, webp, gif; maks 2MB)"
// @Success      201 {object} response.DefaultSuccessResponse
// @Failure      400 {object} response.ErrorResponseDefault
// @Failure      401 {object} response.ErrorResponseDefault
// @Failure      413 {object} response.ErrorResponseDefault
// @Router       /admin/upload [post]
func (h *contentHandler) UploadImageR2(c *fiber.Ctx) error {
	file, err := c.FormFile("image")
	if err != nil {
		return respondError(c, fiber.StatusBadRequest, "File gambar wajib dikirim (field: image)")
	}

	f, err := file.Open()
	if err != nil {
		log.Error().Err(err).Msg("[HANDLER] UploadImageR2 - 1")
		return respondError(c, fiber.StatusInternalServerError, "Gagal membaca file")
	}
	defer f.Close()

	url, err := h.contentService.UploadImageR2(c.UserContext(), entity.FileUploadEntity{
		Body: f,
		Size: file.Size,
	})
	if err != nil {
		return contentError(c, err, "[HANDLER] UploadImageR2 - 2")
	}

	return respondSuccess(c, fiber.StatusCreated, "Gambar berhasil diunggah", fiber.Map{"url_image": url})
}

func NewContentHandler(contentService service.ContentService) ContentHandler {
	return &contentHandler{contentService: contentService}
}
