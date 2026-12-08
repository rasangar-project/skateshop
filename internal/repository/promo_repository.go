package repository

import (
	"rasangar-skate-project/internal/domain"

	"gorm.io/gorm"
)

type PromoRepository struct {
	db *gorm.DB
}

func NewPromoRepository(db *gorm.DB) *PromoRepository {
	return &PromoRepository{db: db}
}

func (r *PromoRepository) FindActive() ([]domain.Promo, error) {
	var promos []domain.Promo
	err := r.db.Where("is_active = ? AND (expired_at IS NULL OR expired_at > NOW())", true).
		Order("id DESC").
		Find(&promos).Error
	return promos, err
}

func (r *PromoRepository) FindAll() ([]domain.Promo, error) {
	var promos []domain.Promo
	err := r.db.Order("id DESC").Find(&promos).Error
	return promos, err
}

func (r *PromoRepository) FindByID(id uint) (*domain.Promo, error) {
	var promo domain.Promo
	if err := r.db.First(&promo, id).Error; err != nil {
		return nil, err
	}
	return &promo, nil
}

func (r *PromoRepository) FindByCodes(codes []string) ([]domain.Promo, error) {
	var promos []domain.Promo
	if len(codes) == 0 {
		return promos, nil
	}
	err := r.db.Where("UPPER(code) IN ? AND is_active = ? AND (expired_at IS NULL OR expired_at > NOW())", codes, true).
		Find(&promos).Error
	return promos, err
}

func (r *PromoRepository) Create(p *domain.Promo) error {
	return r.db.Create(p).Error
}

func (r *PromoRepository) Update(p *domain.Promo) error {
	return r.db.Save(p).Error
}

func (r *PromoRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Promo{}, id).Error
}
