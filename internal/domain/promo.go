package domain

import (
	"time"

	"github.com/lib/pq"
)

type Promo struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	Code                 string         `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Badge                string         `gorm:"size:100;default:'PROMO SPESIAL'" json:"badge"`
	Title                string         `gorm:"size:180;not null" json:"title"`
	Description          string         `json:"description"`
	PromoMode            string         `gorm:"size:20;default:'discount';not null" json:"promo_mode"` // discount | bogo_same | choose_gift
	DiscountType         *string        `gorm:"size:20" json:"discount_type"`                          // percent | fixed (nullable untuk non-discount)
	DiscountValue        float64        `gorm:"type:numeric(12,2);default:0;not null" json:"discount_value"`
	MaxDiscount          float64        `gorm:"type:numeric(12,2);default:0;not null" json:"max_discount"`
	MinPurchase          float64        `gorm:"type:numeric(12,2);default:0;not null" json:"min_purchase"`
	ApplicableCategories pq.StringArray `gorm:"type:text[];default:'{}';not null" json:"applicable_categories"`
	BuyCategories        pq.StringArray `gorm:"type:text[];default:'{}';not null" json:"buy_categories"`
	BuyBrands            pq.StringArray `gorm:"type:text[];default:'{}';not null" json:"buy_brands"`
	BuyProductIDs        pq.Int64Array  `gorm:"type:int[];default:'{}';not null" json:"buy_product_ids"`
	BuyMinQty            int            `gorm:"default:1;not null" json:"buy_min_qty"`
	GetCategories        pq.StringArray `gorm:"type:text[];default:'{}';not null" json:"get_categories"`
	GetProductIDs        pq.Int64Array  `gorm:"type:int[];default:'{}';not null" json:"get_product_ids"`
	GetQty               int            `gorm:"default:0;not null" json:"get_qty"`
	IsActive             bool           `gorm:"default:true;not null" json:"is_active"`
	ShowOnBanner         bool           `gorm:"default:true;not null" json:"show_on_banner"`
	ExpiredAt            *time.Time     `json:"expired_at"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
}

type PromoUpsertRequest struct {
	Code                 string     `json:"code"`
	Badge                string     `json:"badge"`
	Title                string     `json:"title"`
	Description          string     `json:"description"`
	PromoMode            string     `json:"promo_mode"`
	DiscountType         string     `json:"discount_type"`
	DiscountValue        float64    `json:"discount_value"`
	MaxDiscount          float64    `json:"max_discount"`
	MinPurchase          float64    `json:"min_purchase"`
	ApplicableCategories []string   `json:"applicable_categories"`
	BuyCategories        []string   `json:"buy_categories"`
	BuyBrands            []string   `json:"buy_brands"`
	BuyProductIDs        []int64    `json:"buy_product_ids"`
	BuyMinQty            int        `json:"buy_min_qty"`
	GetCategories        []string   `json:"get_categories"`
	GetProductIDs        []int64    `json:"get_product_ids"`
	GetQty               int        `json:"get_qty"`
	IsActive             bool       `json:"is_active"`
	ShowOnBanner         bool       `json:"show_on_banner"`
	ExpiredAt            *time.Time `json:"expired_at"`
}
