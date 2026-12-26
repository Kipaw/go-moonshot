package service

import (
	"context"
	"errors"
	"strings"

	"moonshot/internal/adapter/repository"
	"moonshot/internal/core/domain/entity"
	"moonshot/lib/pagination"

	"gorm.io/gorm"
)

var (
	ErrContentNotFound         = errors.New("artikel tidak ditemukan")
	ErrContentStatusInvalid    = errors.New("status harus draft atau published")
	ErrContentCategoryNotFound = errors.New("kategori tidak ditemukan")
	ErrContentPageOutOfRange   = errors.New("halaman melebihi batas")
)

type ContentService interface {
	GetContents(ctx context.Context, query entity.QueryString) ([]entity.ContentEntity, *entity.Page, error)
	GetContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error)
	GetPublishedContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error)
	CreateContent(ctx context.Context, req entity.ContentEntity) error
	UpdateContent(ctx context.Context, req entity.ContentEntity) error
	DeleteContent(ctx context.Context, id int64) error
}

type contentService struct {
	contentRepository repository.ContentRepository
	pagination        pagination.PaginationInterface
}

func validStatus(s string) bool {
	return s == entity.StatusDraft || s == entity.StatusPublished
}

func mapContentErr(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrContentNotFound
	case errors.Is(err, repository.ErrContentCategoryNotFound):
		return ErrContentCategoryNotFound
	}
	return err
}

func (s *contentService) GetContents(ctx context.Context, q entity.QueryString) ([]entity.ContentEntity, *entity.Page, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.Limit <= 0 {
		q.Limit = 10
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
	if q.Status != "" && !validStatus(q.Status) {
		return nil, nil, ErrContentStatusInvalid
	}

	results, total, err := s.contentRepository.GetContents(ctx, q)
	if err != nil {
		return nil, nil, err
	}

	page, err := s.pagination.AddPagination(int(total), q.Page, q.Limit)
	if err != nil {
		switch {
		case errors.Is(err, pagination.ErrPageEmpty):
			// belum ada artikel itu wajar, bukan error
			return []entity.ContentEntity{}, &entity.Page{Page: q.Page, PerPage: q.Limit}, nil
		case errors.Is(err, pagination.ErrMaxPage):
			return nil, nil, ErrContentPageOutOfRange
		}
		return nil, nil, err
	}

	return results, page, nil
}

func (s *contentService) GetContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error) {
	result, err := s.contentRepository.GetContentByID(ctx, id)
	if err != nil {
		return nil, mapContentErr(err)
	}
	return result, nil
}

// untuk pengunjung: draft dianggap tidak ada
func (s *contentService) GetPublishedContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error) {
	result, err := s.GetContentByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if result.Status != entity.StatusPublished {
		return nil, ErrContentNotFound
	}
	return result, nil
}

func (s *contentService) CreateContent(ctx context.Context, req entity.ContentEntity) error {
	if !validStatus(req.Status) {
		return ErrContentStatusInvalid
	}
	req.Title = strings.TrimSpace(req.Title)

	return mapContentErr(s.contentRepository.CreateContent(ctx, req))
}

func (s *contentService) UpdateContent(ctx context.Context, req entity.ContentEntity) error {
	if !validStatus(req.Status) {
		return ErrContentStatusInvalid
	}
	req.Title = strings.TrimSpace(req.Title)

	return mapContentErr(s.contentRepository.UpdateContent(ctx, req))
}

func (s *contentService) DeleteContent(ctx context.Context, id int64) error {
	return mapContentErr(s.contentRepository.DeleteContent(ctx, id))
}

func NewContentService(contentRepository repository.ContentRepository, p pagination.PaginationInterface) ContentService {
	return &contentService{contentRepository: contentRepository, pagination: p}
}
