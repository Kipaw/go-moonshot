package model

import "time"

type Content struct {
	ID          int64 `gorm:"primaryKey"`
	CategoryID  int64
	CreatedByID int64
	Title       string
	Excerpt     string
	Description string
	Image       *string
	Status      string
	Tags        *string
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Category Category `gorm:"foreignKey:CategoryID"`
	User     User     `gorm:"foreignKey:CreatedByID"`
}
