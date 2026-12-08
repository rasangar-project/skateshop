package usecase

import (
	"errors"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/repository"

	"strings"
)

type ProductUsecase struct {
	repo *repository.ProductRepository
}

func NewProductUsecase(repo *repository.ProductRepository) *ProductUsecase {
	return &ProductUsecase{repo: repo}
}

func (u *ProductUsecase) List(filter domain.ProductFilter) ([]domain.Product, error) {
	return u.repo.FindAll(filter)
}

func (u *ProductUsecase) GetByID(id uint) (*domain.Product, error) {
	return u.repo.FindByID(id)
}

func (u *ProductUsecase) Create(req domain.ProductUpsertRequest) (*domain.Product, error) {
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Brand) == "" || strings.TrimSpace(req.Category) == "" {
		return nil, errors.New("nama, merk, dan kategori produk wajib diisi")
	}
	if req.Price < 0 || req.Stock < 0 {
		return nil, errors.New("harga dan stok tidak boleh bernilai negatif")
	}

	imgURL := strings.TrimSpace(req.ImageURL)
	if imgURL == "" {
		imgURL = "https://placehold.co/600x600/18181B/F97316?text=Rasangar+Skate"
	}

	p := &domain.Product{
		Name:          strings.TrimSpace(req.Name),
		Brand:         strings.TrimSpace(req.Brand),
		Category:      strings.TrimSpace(req.Category),
		Price:         req.Price,
		OriginalPrice: req.OriginalPrice,
		Stock:         req.Stock,
		SoldCount:     0,
		ImageURL:      imgURL,
		Description:   strings.TrimSpace(req.Description),
	}

	if err := u.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *ProductUsecase) Update(id uint, req domain.ProductUpsertRequest) (*domain.Product, error) {
	p, err := u.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	if strings.TrimSpace(req.Name) != "" {
		p.Name = strings.TrimSpace(req.Name)
	}
	if strings.TrimSpace(req.Brand) != "" {
		p.Brand = strings.TrimSpace(req.Brand)
	}
	if strings.TrimSpace(req.Category) != "" {
		p.Category = strings.TrimSpace(req.Category)
	}
	if req.Price >= 0 {
		p.Price = req.Price
	}
	p.OriginalPrice = req.OriginalPrice
	if req.Stock >= 0 {
		p.Stock = req.Stock
	}
	if strings.TrimSpace(req.ImageURL) != "" {
		p.ImageURL = strings.TrimSpace(req.ImageURL)
	}
	p.Description = strings.TrimSpace(req.Description)

	if err := u.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *ProductUsecase) Delete(id uint) error {
	if _, err := u.repo.FindByID(id); err != nil {
		return errors.New("produk tidak ditemukan")
	}
	return u.repo.Delete(id)
}
