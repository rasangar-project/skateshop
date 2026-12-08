package repository

import (
	"rasangar-skate-project/internal/domain"

	"gorm.io/gorm"
)

type ProductRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) FindAll(f domain.ProductFilter) ([]domain.Product, error) {
	var products []domain.Product
	q := r.db.Model(&domain.Product{})

	if f.Category != "" && f.Category != "Semua" {
		q = q.Where("category = ?", f.Category)
	}
	if f.Brand != "" && f.Brand != "ALL" {
		q = q.Where("brand = ?", f.Brand)
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("name ILIKE ? OR brand ILIKE ? OR category ILIKE ?", like, like, like)
	}
	if f.MinPrice > 0 {
		q = q.Where("price >= ?", f.MinPrice)
	}
	if f.MaxPrice > 0 {
		q = q.Where("price <= ?", f.MaxPrice)
	}

	switch f.Sort {
	case "price_asc":
		q = q.Order("price ASC")
	case "price_desc":
		q = q.Order("price DESC")
	case "newest":
		q = q.Order("id DESC")
	default: // most_buy
		q = q.Order("sold_count DESC, id DESC")
	}

	err := q.Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindByID(id uint) (*domain.Product, error) {
	var p domain.Product
	if err := r.db.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *ProductRepository) Create(p *domain.Product) error {
	return r.db.Create(p).Error
}

func (r *ProductRepository) Update(p *domain.Product) error {
	return r.db.Save(p).Error
}

func (r *ProductRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Product{}, id).Error
}
