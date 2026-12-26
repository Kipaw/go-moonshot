package pagination

import (
	"moonshot/internal/core/domain/entity"
)

type PaginationInterface interface {
	AddPagination(totalData, page, perPage int) (*entity.Page, error)
}

type Options struct{}

func (o *Options) AddPagination(totalData, page, perPage int) (*entity.Page, error) {
	if totalData < 0 {
		return nil, ErrPage
	}
	if totalData == 0 {
		return nil, ErrPageEmpty
	}
	if page <= 0 || perPage <= 0 {
		return nil, ErrPageInvalid
	}

	totalPages := (totalData + perPage - 1) / perPage
	if page > totalPages {
		return nil, ErrMaxPage
	}

	return &entity.Page{
		Page:       page,
		PerPage:    perPage,
		TotalData:  totalData,
		TotalPages: totalPages,
	}, nil
}

func NewPagination() PaginationInterface {
	return new(Options)
}
