package usecase

import (
	"errors"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/repository"

	"strings"
)

type CartUsecase struct {
	cartRepo    *repository.CartRepository
	productRepo *repository.ProductRepository
}

func NewCartUsecase(cartRepo *repository.CartRepository, productRepo *repository.ProductRepository) *CartUsecase {
	return &CartUsecase{cartRepo: cartRepo, productRepo: productRepo}
}

func (u *CartUsecase) GetUserCart(userID uint) ([]domain.CartItem, error) {
	return u.cartRepo.FindByUserID(userID)
}

func (u *CartUsecase) AddItem(userID uint, req domain.AddToCartRequest) error {
	if req.ProductID == 0 {
		return errors.New("product_id tidak valid")
	}
	qty := req.Quantity
	if qty <= 0 {
		qty = 1
	}

	product, err := u.productRepo.FindByID(req.ProductID)
	if err != nil {
		return errors.New("produk tidak ditemukan")
	}
	if product.Stock <= 0 {
		return errors.New("stok produk sedang habis")
	}

	var promoCodePtr *string
	if code := strings.ToUpper(strings.TrimSpace(req.PromoCode)); code != "" {
		promoCodePtr = &code
	}

	existing, err := u.cartRepo.FindItem(userID, req.ProductID, req.IsFreeGift)
	if err == nil && existing != nil {
		newQty := existing.Quantity + qty
		if newQty > product.Stock {
			return errors.New("jumlah melebihi stok tersedia")
		}
		existing.Quantity = newQty
		if promoCodePtr != nil {
			existing.PromoCode = promoCodePtr
		}
		return u.cartRepo.Update(existing)
	}

	if qty > product.Stock {
		return errors.New("jumlah melebihi stok tersedia")
	}

	item := &domain.CartItem{
		UserID:     userID,
		ProductID:  req.ProductID,
		Quantity:   qty,
		IsFreeGift: req.IsFreeGift,
		PromoCode:  promoCodePtr,
	}
	return u.cartRepo.Create(item)
}

func (u *CartUsecase) UpdateQuantity(userID, productID uint, req domain.UpdateCartQtyRequest) error {
	if req.Quantity <= 0 {
		return u.cartRepo.DeleteItem(userID, productID, req.IsFreeGift)
	}

	product, err := u.productRepo.FindByID(productID)
	if err != nil {
		return errors.New("produk tidak ditemukan")
	}
	if req.Quantity > product.Stock {
		return errors.New("stok produk tidak mencukupi")
	}

	item, err := u.cartRepo.FindItem(userID, productID, req.IsFreeGift)
	if err != nil {
		return errors.New("item tidak ditemukan di keranjang")
	}

	item.Quantity = req.Quantity
	return u.cartRepo.Update(item)
}

func (u *CartUsecase) RemoveItem(userID, productID uint, isFreeGift bool) error {
	return u.cartRepo.DeleteItem(userID, productID, isFreeGift)
}
