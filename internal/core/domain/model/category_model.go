package model

import "time"

type Category struct {
	ID          int64 `gorm:"primaryKey"`
	CreatedByID int64
	Title       string
	Slug        string
	CreatedAt   time.Time
	UpdatedAt   time.Time

	User User `gorm:"foreignKey:CreatedByID"`
}
