package domain

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Name          string         `gorm:"size:180;not null" json:"name"`
	Brand         string         `gorm:"size:80;not null" json:"brand"`
	Category      string         `gorm:"size:60;not null" json:"category"`
	Price         float64        `gorm:"type:numeric(12,2);not null" json:"price"`
	OriginalPrice *float64       `gorm:"type:numeric(12,2)" json:"original_price"`
	Stock         int            `gorm:"not null;default:0" json:"stock"`
	SoldCount     int            `gorm:"not null;default:0" json:"sold_count"`
	ImageURL      string         `gorm:"size:255;not null" json:"image_url"`
	Description   string         `json:"description"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

type ProductFilter struct {
	Category string
	Brand    string
	Search   string
	MinPrice float64
	MaxPrice float64
	Sort     string // most_buy | price_asc | price_desc | newest
}

type ProductUpsertRequest struct {
	Name          string   `json:"name"`
	Brand         string   `json:"brand"`
	Category      string   `json:"category"`
	Price         float64  `json:"price"`
	OriginalPrice *float64 `json:"original_price"`
	Stock         int      `json:"stock"`
	ImageURL      string   `json:"image_url"`
	Description   string   `json:"description"`
}
