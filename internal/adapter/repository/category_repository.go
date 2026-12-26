package repository

import (
	"context"
	"errors"
	"fmt"

	"moonshot/internal/core/domain/entity"
	"moonshot/internal/core/domain/model"

	"github.com/rs/zerolog/log"
	"gorm.io/gorm"
)

var ErrCategoryHasContents = errors.New("kategori masih dipakai oleh artikel")

type CategoryRepository interface {
	GetCategories(ctx context.Context) ([]entity.CategoryEntity, error)
	GetCategoryByID(ctx context.Context, id int64) (*entity.CategoryEntity, error)
	CreateCategory(ctx context.Context, req entity.CategoryEntity) error
	EditCategoryByID(ctx context.Context, req entity.CategoryEntity) error
	DeleteCategory(ctx context.Context, id int64) error
}

type categoryRepository struct {
	db *gorm.DB
}

// uniqueSlug: kalau slug sudah dipakai, tambah -2, -3, dst.
// excludeID dipakai saat edit supaya kategori itu sendiri tidak dihitung.
func (c *categoryRepository) uniqueSlug(ctx context.Context, base string, excludeID int64) (string, error) {
	slug := base
	for i := 2; ; i++ {
		q := c.db.WithContext(ctx).Model(&model.Category{}).Where("slug = ?", slug)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}

		var count int64
		if err := q.Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
}

func (c *categoryRepository) GetCategories(ctx context.Context) ([]entity.CategoryEntity, error) {
	var categories []model.Category

	err := c.db.WithContext(ctx).Order("created_at DESC").Preload("User").Find(&categories).Error
	if err != nil {
		log.Error().Err(err).Msg("[CategoryRepository-1] GetCategories")
		return nil, err
	}

	results := make([]entity.CategoryEntity, 0, len(categories))
	for _, val := range categories {
		results = append(results, entity.CategoryEntity{
			ID:    val.ID,
			Title: val.Title,
			Slug:  val.Slug,
			User: entity.UserEntity{
				ID:    val.User.ID,
				Name:  val.User.Name,
				Email: val.User.Email,
			},
		})
	}

	return results, nil
}

func (c *categoryRepository) GetCategoryByID(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	var category model.Category

	err := c.db.WithContext(ctx).Where("id = ?", id).Preload("User").First(&category).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Error().Err(err).Msg("[CategoryRepository-2] GetCategoryByID")
		}
		return nil, err
	}

	return &entity.CategoryEntity{
		ID:    category.ID,
		Title: category.Title,
		Slug:  category.Slug,
		User: entity.UserEntity{
			ID:    category.User.ID,
			Name:  category.User.Name,
			Email: category.User.Email,
		},
	}, nil
}

func (c *categoryRepository) CreateCategory(ctx context.Context, req entity.CategoryEntity) error {
	slug, err := c.uniqueSlug(ctx, req.Slug, 0)
	if err != nil {
		log.Error().Err(err).Msg("[CategoryRepository-3] CreateCategory slug")
		return err
	}

	category := model.Category{
		Title:       req.Title,
		Slug:        slug,
		CreatedByID: req.User.ID,
	}

	if err := c.db.WithContext(ctx).Create(&category).Error; err != nil {
		log.Error().Err(err).Msg("[CategoryRepository-4] CreateCategory")
		return err
	}

	return nil
}

func (c *categoryRepository) EditCategoryByID(ctx context.Context, req entity.CategoryEntity) error {
	slug, err := c.uniqueSlug(ctx, req.Slug, req.ID)
	if err != nil {
		log.Error().Err(err).Msg("[CategoryRepository-5] EditCategoryByID slug")
		return err
	}

	result := c.db.WithContext(ctx).
		Model(&model.Category{}).
		Where("id = ?", req.ID).
		Updates(map[string]any{
			"title": req.Title,
			"slug":  slug,
		})
	if result.Error != nil {
		log.Error().Err(result.Error).Msg("[CategoryRepository-6] EditCategoryByID")
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func (c *categoryRepository) DeleteCategory(ctx context.Context, id int64) error {
	var count int64
	err := c.db.WithContext(ctx).Model(&model.Content{}).Where("category_id = ?", id).Count(&count).Error
	if err != nil {
		log.Error().Err(err).Msg("[CategoryRepository-7] DeleteCategory count")
		return err
	}
	if count > 0 {
		return ErrCategoryHasContents
	}

	result := c.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Category{})
	if result.Error != nil {
		log.Error().Err(result.Error).Msg("[CategoryRepository-8] DeleteCategory")
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}
