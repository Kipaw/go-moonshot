package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"moonshot/internal/adapter/cloudflare"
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
	ErrImageTooLarge           = errors.New("ukuran gambar maksimal 2MB")
	ErrImageTypeInvalid        = errors.New("file harus berupa gambar (jpg, png, webp, gif)")
)

const maxImageSize = 2 << 20 // 2MB

var allowedImageTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
	"image/gif":  ".gif",
}

type ContentService interface {
	GetContents(ctx context.Context, query entity.QueryString) ([]entity.ContentEntity, *entity.Page, error)
	GetContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error)
	GetPublishedContentByID(ctx context.Context, id int64) (*entity.ContentEntity, error)
	CreateContent(ctx context.Context, req entity.ContentEntity) error
	UpdateContent(ctx context.Context, req entity.ContentEntity) error
	DeleteContent(ctx context.Context, id int64) error
	UploadImageR2(ctx context.Context, req entity.FileUploadEntity) (string, error)
}

type contentService struct {
	contentRepository repository.ContentRepository
	pagination        pagination.PaginationInterface
	r2                cloudflare.CloudflareR2Adapter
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

func (s *contentService) UploadImageR2(ctx context.Context, req entity.FileUploadEntity) (string, error) {
	if req.Size > maxImageSize {
		return "", ErrImageTooLarge
	}

	// tipe file dideteksi dari isinya, bukan dari nama file
	head := make([]byte, 512)
	n, err := req.Body.Read(head)
	if err != nil && err != io.EOF {
		return "", err
	}
	contentType := http.DetectContentType(head[:n])
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return "", ErrImageTypeInvalid
	}
	if _, err := req.Body.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	random := make([]byte, 4)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	req.Name = fmt.Sprintf("contents/%d-%s%s", time.Now().UnixNano(), hex.EncodeToString(random), ext)
	req.ContentType = contentType

	return s.r2.UploadImage(ctx, req)
}

func NewContentService(
	contentRepository repository.ContentRepository,
	p pagination.PaginationInterface,
	r2 cloudflare.CloudflareR2Adapter,
) ContentService {
	return &contentService{contentRepository: contentRepository, pagination: p, r2: r2}
}
