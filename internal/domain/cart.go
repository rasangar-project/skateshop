package domain

import "time"

type CartItem struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"not null" json:"user_id"`
	ProductID  uint      `gorm:"not null" json:"product_id"`
	Quantity   int       `gorm:"default:1;not null" json:"quantity"`
	IsFreeGift bool      `gorm:"default:false;not null" json:"is_free_gift"`
	PromoCode  *string   `gorm:"size:50" json:"promo_code"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Product Product `gorm:"foreignKey:ProductID" json:"product"`
}

type AddToCartRequest struct {
	ProductID  uint   `json:"product_id"`
	Quantity   int    `json:"quantity"`
	IsFreeGift bool   `json:"is_free_gift"`
	PromoCode  string `json:"promo_code"`
}

type UpdateCartQtyRequest struct {
	Quantity   int  `json:"quantity"`
	IsFreeGift bool `json:"is_free_gift"`
}
