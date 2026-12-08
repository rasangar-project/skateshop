package domain

import "time"

type Order struct {
	ID              uint        `gorm:"primaryKey" json:"id"`
	OrderCode       string      `gorm:"size:50;uniqueIndex;not null" json:"order_code"`
	UserID          *uint       `json:"user_id"`
	CustomerName    string      `gorm:"size:120;not null" json:"customer_name"`
	SalesChannel    string      `gorm:"size:30;default:'online';not null" json:"sales_channel"` // online | offline_pos
	Subtotal        float64     `gorm:"type:numeric(14,2);not null" json:"subtotal"`
	DiscountAmount  float64     `gorm:"type:numeric(14,2);default:0;not null" json:"discount_amount"`
	NetTotal        float64     `gorm:"type:numeric(14,2);not null" json:"net_total"`
	AppliedPromos   string      `gorm:"type:jsonb;default:'[]';not null" json:"applied_promos"`
	Status          string      `gorm:"size:30;default:'completed';not null" json:"status"` // pending | paid | completed | cancelled
	Notes           string      `json:"notes"`
	TransactionDate time.Time   `gorm:"not null" json:"transaction_date"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
	Items           []OrderItem `gorm:"foreignKey:OrderID" json:"items"`
}

type OrderItem struct {
	ID              uint    `gorm:"primaryKey" json:"id"`
	OrderID         uint    `gorm:"not null" json:"order_id"`
	ProductID       *uint   `json:"product_id"`
	ProductName     string  `gorm:"size:180;not null" json:"product_name"`
	ProductCategory string  `gorm:"size:60;not null" json:"product_category"`
	UnitPrice       float64 `gorm:"type:numeric(12,2);not null" json:"unit_price"`
	Quantity        int     `gorm:"not null" json:"quantity"`
	ItemDiscount    float64 `gorm:"type:numeric(12,2);default:0;not null" json:"item_discount"`
	Subtotal        float64 `gorm:"type:numeric(14,2);not null" json:"subtotal"`
	IsFreeGift      bool    `gorm:"default:false;not null" json:"is_free_gift"`
	PromoCode       *string `gorm:"size:50" json:"promo_code"`
}

type CheckoutRequest struct {
	PromoCodes []string `json:"promo_codes"`
	Notes      string   `json:"notes"`
}

type ManualSaleRequest struct {
	TransactionDate string  `json:"transaction_date"` // YYYY-MM-DD
	CustomerName    string  `json:"customer_name"`
	ItemsSummary    string  `json:"items_summary"`
	Units           int     `json:"units"`
	Subtotal        float64 `json:"subtotal"`
	DiscountAmount  float64 `json:"discount_amount"`
	Status          string  `json:"status"`
}

// SalesRecapRow memetakan hasil query SQL View (v_sales_recap_daily / monthly / yearly)
type SalesRecapRow struct {
	PeriodKey         string  `json:"period_key"`
	PeriodLabel       string  `json:"period_label"`
	TotalTransactions int64   `json:"total_transactions"`
	GrossRevenue      float64 `json:"gross_revenue"`
	TotalDiscount     float64 `json:"total_discount"`
	NetRevenue        float64 `json:"net_revenue"`
}
