package entity

import "io"

type FileUploadEntity struct {
	Name        string
	ContentType string
	Size        int64
	Body        io.ReadSeeker
}
