package pagination

import "errors"

var (
	ErrPage        = errors.New("pagination error")
	ErrPageEmpty   = errors.New("data tidak ditemukan")
	ErrPageInvalid = errors.New("parameter halaman tidak valid")
	ErrMaxPage     = errors.New("halaman melebihi batas")
)
