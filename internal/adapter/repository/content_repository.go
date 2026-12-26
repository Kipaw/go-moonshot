package repository

import (
	"context"
	"errors"
	"strings"

	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/domain/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

var ErrContentCategoryNotFound = errors.New("kategori tidak ditemukan")

// whitelist kolom urutan, mencegah SQL injection lewat query string
var allowedOrderBy = map[string]string{
	"created_at": "contents.created_at",
	"updated_at": "contents.updated_at",
	"title":      "contents.title",
}

type ContentRepository interface {
	GetContents(ctx context.Context, query entity.QueryString) ([]entity.ContentEntity, int64, error)
	GetContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error)
	CreateContent(ctx context.Context, req entity.ContentEntity) error
	UpdateContent(ctx context.Context, req entity.ContentEntity) error
	DeleteContent(ctx context.Context, id int64) error
}

type contentRepository struct {
	db *gorm.DB
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func toContentEntity(m model.Content) entity.ContentEntity {
	tags := []string{}
	if m.Tags != nil && *m.Tags != "" {
		tags = strings.Split(*m.Tags, ",")
	}

	image := ""
	if m.Image != nil {
		image = *m.Image
	}

	return entity.ContentEntity{
		ID:          m.ID,
		Title:       m.Title,
		Excerpt:     m.Excerpt,
		Description: m.Description,
		Image:       image,
		Tags:        tags,
		Status:      m.Status,
		CategoryID:  m.CategoryID,
		CreatedByID: m.CreatedByID,
		CreatedAt:   m.CreatedAt,
		Category: entity.CategoryEntity{
			ID:    m.Category.ID,
			Title: m.Category.Title,
			Slug:  m.Category.Slug,
		},
		User: entity.UserEntity{
			ID:   m.User.ID,
			Name: m.User.Name,
		},
	}
}

func applyContentFilters(db *gorm.DB, q entity.QueryString) *gorm.DB {
	if q.Search != "" {
		like := "%" + q.Search + "%"
		db = db.Where("contents.title ILIKE ? OR contents.excerpt ILIKE ? OR contents.description ILIKE ?", like, like, like)
	}
	if q.Status != "" {
		db = db.Where("contents.status = ?", q.Status)
	}
	if q.CategoryID > 0 {
		db = db.Where("contents.category_id = ?", q.CategoryID)
	}
	return db
}

func (c *contentRepository) categoryExists(ctx context.Context, id int64) (bool, error) {
	var count int64
	err := c.db.WithContext(ctx).Model(&model.Category{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (c *contentRepository) GetContents(ctx context.Context, q entity.QueryString) ([]entity.ContentEntity, int64, error) {
	var total int64
	err := applyContentFilters(c.db.WithContext(ctx).Model(&model.Content{}), q).Count(&total).Error
	if err != nil {
		log.Error().Err(err).Msg("[ContentRepository-1] GetContents count")
		return nil, 0, err
	}

	col, ok := allowedOrderBy[q.OrderBy]
	if !ok {
		col = allowedOrderBy["created_at"]
	}
	dir := "DESC"
	if strings.EqualFold(q.OrderType, "asc") {
		dir = "ASC"
	}

	var contents []model.Content
	err = applyContentFilters(c.db.WithContext(ctx), q).
		Preload("Category").
		Preload("User").
		Order(col + " " + dir).
		Limit(q.Limit).
		Offset((q.Page - 1) * q.Limit).
		Find(&contents).Error
	if err != nil {
		log.Error().Err(err).Msg("[ContentRepository-2] GetContents find")
		return nil, 0, err
	}

	results := make([]entity.ContentEntity, 0, len(contents))
	for _, m := range contents {
		results = append(results, toContentEntity(m))
	}

	return results, total, nil
}

func (c *contentRepository) GetContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error) {
	var m model.Content

	err := c.db.WithContext(ctx).
		Preload("Category").
		Preload("User").
		Where("id = ?", id).
		First(&m).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Error().Err(err).Msg("[ContentRepository-3] GetContentByID")
		}
		return nil, err
	}

	result := toContentEntity(m)
	return &result, nil
}

func (c *contentRepository) CreateContent(ctx context.Context, req entity.ContentEntity) error {
	exists, err := c.categoryExists(ctx, req.CategoryID)
	if err != nil {
		log.Error().Err(err).Msg("[ContentRepository-4] CreateContent category")
		return err
	}
	if !exists {
		return ErrContentCategoryNotFound
	}

	m := model.Content{
		Title:       req.Title,
		Excerpt:     req.Excerpt,
		Description: req.Description,
		Image:       strPtr(req.Image),
		Tags:        strPtr(strings.Join(req.Tags, ",")),
		Status:      req.Status,
		CategoryID:  req.CategoryID,
		CreatedByID: req.CreatedByID,
	}

	if err := c.db.WithContext(ctx).Create(&m).Error; err != nil {
		log.Error().Err(err).Msg("[ContentRepository-5] CreateContent")
		return err
	}

	return nil
}

func (c *contentRepository) UpdateContent(ctx context.Context, req entity.ContentEntity) error {
	exists, err := c.categoryExists(ctx, req.CategoryID)
	if err != nil {
		log.Error().Err(err).Msg("[ContentRepository-6] UpdateContent category")
		return err
	}
	if !exists {
		return ErrContentCategoryNotFound
	}

	// map eksplisit: nilai kosong (misal gambar) tetap ikut ter-update,
	// dan created_by_id sengaja tidak disentuh
	result := c.db.WithContext(ctx).
		Model(&model.Content{}).
		Where("id = ?", req.ID).
		Updates(map[string]any{
			"title":       req.Title,
			"excerpt":     req.Excerpt,
			"description": req.Description,
			"image":       strPtr(req.Image),
			"tags":        strPtr(strings.Join(req.Tags, ",")),
			"status":      req.Status,
			"category_id": req.CategoryID,
		})
	if result.Error != nil {
		log.Error().Err(result.Error).Msg("[ContentRepository-7] UpdateContent")
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (c *contentRepository) DeleteContent(ctx context.Context, id int64) error {
	result := c.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Content{})
	if result.Error != nil {
		log.Error().Err(result.Error).Msg("[ContentRepository-8] DeleteContent")
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func NewContentRepository(db *gorm.DB) ContentRepository {
	return &contentRepository{db: db}
}
