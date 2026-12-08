package repository

import (
	"rasangar-skate-project/internal/domain"

	"gorm.io/gorm"
)

type CartRepository struct {
	db *gorm.DB
}

func NewCartRepository(db *gorm.DB) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) FindByUserID(userID uint) ([]domain.CartItem, error) {
	var items []domain.CartItem
	err := r.db.Preload("Product").
		Where("user_id = ?", userID).
		Order("is_free_gift ASC, created_at ASC").
		Find(&items).Error
	return items, err
}

func (r *CartRepository) FindItem(userID, productID uint, isFreeGift bool) (*domain.CartItem, error) {
	var item domain.CartItem
	err := r.db.Where("user_id = ? AND product_id = ? AND is_free_gift = ?", userID, productID, isFreeGift).
		First(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CartRepository) Create(item *domain.CartItem) error {
	return r.db.Create(item).Error
}

func (r *CartRepository) Update(item *domain.CartItem) error {
	return r.db.Save(item).Error
}

func (r *CartRepository) DeleteItem(userID, productID uint, isFreeGift bool) error {
	return r.db.Where("user_id = ? AND product_id = ? AND is_free_gift = ?", userID, productID, isFreeGift).
		Delete(&domain.CartItem{}).Error
}

func (r *CartRepository) ClearUserCart(tx *gorm.DB, userID uint) error {
	db := r.db
	if tx != nil {
		db = tx
	}
	return db.Where("user_id = ?", userID).Delete(&domain.CartItem{}).Error
}
