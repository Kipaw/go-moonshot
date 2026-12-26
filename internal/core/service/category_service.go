package service

import (
	"context"
	"errors"
	"strings"

	"moonshot/internal/adapter/repository"
	"moonshot/internal/core/domain/entity"
	"moonshot/lib/conv"

	"gorm.io/gorm"
)

var (
	ErrCategoryNotFound     = errors.New("kategori tidak ditemukan")
	ErrCategoryInUse        = errors.New("kategori masih dipakai oleh artikel")
	ErrCategoryTitleInvalid = errors.New("judul kategori tidak valid")
)

type CategoryService interface {
	GetCategories(ctx context.Context) ([]entity.CategoryEntity, error)
	GetCategoryByID(ctx context.Context, id int64) (*entity.CategoryEntity, error)
	CreateCategory(ctx context.Context, req entity.CategoryEntity) error
	EditCategoryByID(ctx context.Context, req entity.CategoryEntity) error
	DeleteCategory(ctx context.Context, id int64) error
}

type categoryService struct {
	categoryRepository repository.CategoryRepository
}

func mapCategoryErr(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrCategoryNotFound
	case errors.Is(err, repository.ErrCategoryHasContents):
		return ErrCategoryInUse
	}
	return err
}

func (s *categoryService) GetCategories(ctx context.Context) ([]entity.CategoryEntity, error) {
	return s.categoryRepository.GetCategories(ctx)
}

func (s *categoryService) GetCategoryByID(ctx context.Context, id int64) (*entity.CategoryEntity, error) {
	result, err := s.categoryRepository.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, mapCategoryErr(err)
	}
	return result, nil
}

func (s *categoryService) CreateCategory(ctx context.Context, req entity.CategoryEntity) error {
	req.Title = strings.TrimSpace(req.Title)
	req.Slug = conv.GenerateSlug(req.Title)
	if req.Slug == "" {
		return ErrCategoryTitleInvalid
	}

	return mapCategoryErr(s.categoryRepository.CreateCategory(ctx, req))
}

func (s *categoryService) EditCategoryByID(ctx context.Context, req entity.CategoryEntity) error {
	req.Title = strings.TrimSpace(req.Title)
	req.Slug = conv.GenerateSlug(req.Title)
	if req.Slug == "" {
		return ErrCategoryTitleInvalid
	}

	return mapCategoryErr(s.categoryRepository.EditCategoryByID(ctx, req))
}

func (s *categoryService) DeleteCategory(ctx context.Context, id int64) error {
	return mapCategoryErr(s.categoryRepository.DeleteCategory(ctx, id))
}

func NewCategoryService(categoryRepository repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepository: categoryRepository}
}
