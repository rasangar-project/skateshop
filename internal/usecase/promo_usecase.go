package usecase

import (
	"errors"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/repository"

	"strings"

	"github.com/lib/pq"
)

type PromoUsecase struct {
	repo *repository.PromoRepository
}

func NewPromoUsecase(repo *repository.PromoRepository) *PromoUsecase {
	return &PromoUsecase{repo: repo}
}

func (u *PromoUsecase) ListActive() ([]domain.Promo, error) {
	return u.repo.FindActive()
}

func (u *PromoUsecase) ListAll() ([]domain.Promo, error) {
	return u.repo.FindAll()
}

func (u *PromoUsecase) Create(req domain.PromoUpsertRequest) (*domain.Promo, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	title := strings.TrimSpace(req.Title)
	if code == "" || title == "" {
		return nil, errors.New("kode promo dan judul promo wajib diisi")
	}

	mode := req.PromoMode
	if mode == "" {
		mode = "discount"
	}

	var discountType *string
	if mode == "discount" {
		if req.DiscountType != "percent" && req.DiscountType != "fixed" {
			return nil, errors.New("jenis diskon harus 'percent' atau 'fixed'")
		}
		if req.DiscountValue <= 0 {
			return nil, errors.New("nilai diskon harus lebih dari 0")
		}
		dt := req.DiscountType
		discountType = &dt
	}

	badge := strings.TrimSpace(req.Badge)
	if badge == "" {
		badge = "PROMO SPESIAL"
	}
	buyMinQty := req.BuyMinQty
	if buyMinQty < 1 {
		buyMinQty = 1
	}

	p := &domain.Promo{
		Code:                 code,
		Badge:                badge,
		Title:                title,
		Description:          strings.TrimSpace(req.Description),
		PromoMode:            mode,
		DiscountType:         discountType,
		DiscountValue:        req.DiscountValue,
		MaxDiscount:          req.MaxDiscount,
		MinPurchase:          req.MinPurchase,
		ApplicableCategories: pq.StringArray(nonNilStrings(req.ApplicableCategories)),
		BuyCategories:        pq.StringArray(nonNilStrings(req.BuyCategories)),
		BuyBrands:            pq.StringArray(nonNilStrings(req.BuyBrands)),
		BuyProductIDs:        pq.Int64Array(nonNilInts(req.BuyProductIDs)),
		BuyMinQty:            buyMinQty,
		GetCategories:        pq.StringArray(nonNilStrings(req.GetCategories)),
		GetProductIDs:        pq.Int64Array(nonNilInts(req.GetProductIDs)),
		GetQty:               req.GetQty,
		IsActive:             req.IsActive,
		ShowOnBanner:         req.ShowOnBanner,
		ExpiredAt:            req.ExpiredAt,
	}

	if err := u.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *PromoUsecase) Update(id uint, req domain.PromoUpsertRequest) (*domain.Promo, error) {
	p, err := u.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("promo tidak ditemukan")
	}

	if code := strings.ToUpper(strings.TrimSpace(req.Code)); code != "" {
		p.Code = code
	}
	if title := strings.TrimSpace(req.Title); title != "" {
		p.Title = title
	}
	if req.Badge != "" {
		p.Badge = strings.TrimSpace(req.Badge)
	}
	p.Description = strings.TrimSpace(req.Description)

	if req.PromoMode != "" {
		p.PromoMode = req.PromoMode
	}

	if p.PromoMode == "discount" {
		if req.DiscountType != "percent" && req.DiscountType != "fixed" {
			return nil, errors.New("jenis diskon harus 'percent' atau 'fixed'")
		}
		if req.DiscountValue <= 0 {
			return nil, errors.New("nilai diskon harus lebih dari 0")
		}
		dt := req.DiscountType
		p.DiscountType = &dt
		p.DiscountValue = req.DiscountValue
		p.MaxDiscount = req.MaxDiscount
		p.MinPurchase = req.MinPurchase
	} else {
		p.DiscountType = nil
		p.DiscountValue = 0
	}

	p.ApplicableCategories = pq.StringArray(nonNilStrings(req.ApplicableCategories))
	p.BuyCategories = pq.StringArray(nonNilStrings(req.BuyCategories))
	p.BuyBrands = pq.StringArray(nonNilStrings(req.BuyBrands))
	p.BuyProductIDs = pq.Int64Array(nonNilInts(req.BuyProductIDs))
	if req.BuyMinQty >= 1 {
		p.BuyMinQty = req.BuyMinQty
	}
	p.GetCategories = pq.StringArray(nonNilStrings(req.GetCategories))
	p.GetProductIDs = pq.Int64Array(nonNilInts(req.GetProductIDs))
	p.GetQty = req.GetQty
	p.IsActive = req.IsActive
	p.ShowOnBanner = req.ShowOnBanner
	p.ExpiredAt = req.ExpiredAt

	if err := u.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *PromoUsecase) ToggleActive(id uint) (*domain.Promo, error) {
	p, err := u.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("promo tidak ditemukan")
	}
	p.IsActive = !p.IsActive
	if err := u.repo.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (u *PromoUsecase) Delete(id uint) error {
	if _, err := u.repo.FindByID(id); err != nil {
		return errors.New("promo tidak ditemukan")
	}
	return u.repo.Delete(id)
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func nonNilInts(s []int64) []int64 {
	if s == nil {
		return []int64{}
	}
	return s
}
