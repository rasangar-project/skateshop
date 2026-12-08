package repository

import (
	"fmt"
	"rasangar-skate-project/internal/domain"

	"gorm.io/gorm"
)

type OrderRepository struct {
	db *gorm.DB
}

func NewOrderRepository(db *gorm.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) DB() *gorm.DB {
	return r.db
}

func (r *OrderRepository) FindAll() ([]domain.Order, error) {
	var orders []domain.Order
	err := r.db.Preload("Items").Order("transaction_date DESC, id DESC").Find(&orders).Error
	return orders, err
}

func (r *OrderRepository) FindByID(id uint) (*domain.Order, error) {
	var order domain.Order
	if err := r.db.Preload("Items").First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *OrderRepository) Create(tx *gorm.DB, order *domain.Order) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.Create(order).Error
}

func (r *OrderRepository) Update(order *domain.Order) error {
	return r.db.Save(order).Error
}

func (r *OrderRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Order{}, id).Error
}

// GetSalesRecap membaca langsung dari SQL View (v_sales_recap_daily / monthly / yearly)
func (r *OrderRepository) GetSalesRecap(period string) ([]domain.SalesRecapRow, error) {
	viewName := "v_sales_recap_monthly"
	switch period {
	case "daily":
		viewName = "v_sales_recap_daily"
	case "yearly":
		viewName = "v_sales_recap_yearly"
	}

	var rows []domain.SalesRecapRow
	query := fmt.Sprintf("SELECT period_key, TRIM(period_label) AS period_label, total_transactions, gross_revenue, total_discount, net_revenue FROM %s LIMIT 36", viewName)
	err := r.db.Raw(query).Scan(&rows).Error
	return rows, err
}
