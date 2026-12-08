package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/repository"

	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OrderUsecase struct {
	orderRepo *repository.OrderRepository
	cartRepo  *repository.CartRepository
	promoRepo *repository.PromoRepository
	userRepo  *repository.UserRepository
}

func NewOrderUsecase(
	orderRepo *repository.OrderRepository,
	cartRepo *repository.CartRepository,
	promoRepo *repository.PromoRepository,
	userRepo *repository.UserRepository,
) *OrderUsecase {
	return &OrderUsecase{
		orderRepo: orderRepo,
		cartRepo:  cartRepo,
		promoRepo: promoRepo,
		userRepo:  userRepo,
	}
}

type appliedPromoSummary struct {
	Code     string  `json:"code"`
	Discount float64 `json:"discount"`
}

// Checkout memproses transaksi secara atomik: mengunci stok, menghitung multi-promo & BXGY, mencatat order, dan mengosongkan keranjang.
func (u *OrderUsecase) Checkout(userID uint, req domain.CheckoutRequest) (*domain.Order, error) {
	user, err := u.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	cartItems, err := u.cartRepo.FindByUserID(userID)
	if err != nil || len(cartItems) == 0 {
		return nil, errors.New("keranjang belanja masih kosong")
	}

	// Normalisasi daftar kode promo dari request
	var upperCodes []string
	for _, c := range req.PromoCodes {
		if clean := strings.ToUpper(strings.TrimSpace(c)); clean != "" && !slices.Contains(upperCodes, clean) {
			upperCodes = append(upperCodes, clean)
		}
	}
	promos, err := u.promoRepo.FindByCodes(upperCodes)
	if err != nil {
		return nil, err
	}

	var createdOrder *domain.Order

	err = u.orderRepo.DB().Transaction(func(tx *gorm.DB) error {
		type evalLine struct {
			product      domain.Product
			qty          int
			isFreeGift   bool
			lineGross    float64
			itemDiscount float64
			appliedCode  *string
			discountedBy bool
		}

		var lines []evalLine
		var grossSubtotal float64

		// 1. Kunci baris produk (FOR UPDATE) & validasi stok aktual
		for _, ci := range cartItems {
			var prod domain.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&prod, ci.ProductID).Error; err != nil {
				return fmt.Errorf("produk ID %d tidak ditemukan", ci.ProductID)
			}
			if prod.Stock < ci.Quantity {
				return fmt.Errorf("stok '%s' tidak mencukupi (tersisa %d unit)", prod.Name, prod.Stock)
			}

			lineGross := prod.Price * float64(ci.Quantity)
			grossSubtotal += lineGross

			lines = append(lines, evalLine{
				product:    prod,
				qty:        ci.Quantity,
				isFreeGift: ci.IsFreeGift,
				lineGross:  lineGross,
			})
		}

		var totalDiscount float64
		var appliedSummaries []appliedPromoSummary

		// 2. Evaluasi setiap promo aktif yang dimasukkan user
		for _, promo := range promos {
			switch promo.PromoMode {
			case "discount":
				allowedCats := []string(promo.ApplicableCategories)
				var eligibleIndices []int
				var eligibleSubtotal float64

				for i, l := range lines {
					if l.isFreeGift || l.discountedBy {
						continue
					}
					if len(allowedCats) == 0 || slices.Contains(allowedCats, l.product.Category) {
						eligibleIndices = append(eligibleIndices, i)
						eligibleSubtotal += l.lineGross
					}
				}

				if eligibleSubtotal <= 0 || eligibleSubtotal < promo.MinPurchase {
					continue
				}

				var disc float64
				if promo.DiscountType != nil && *promo.DiscountType == "percent" {
					disc = math.Round(eligibleSubtotal * (promo.DiscountValue / 100.0))
					if promo.MaxDiscount > 0 && disc > promo.MaxDiscount {
						disc = promo.MaxDiscount
					}
				} else {
					disc = math.Min(eligibleSubtotal, promo.DiscountValue)
				}

				if disc > 0 {
					// Distribusikan potongan secara proporsional ke item eligible
					var allocated float64
					for idxPos, lineIdx := range eligibleIndices {
						lines[lineIdx].discountedBy = true
						codeCopy := promo.Code
						lines[lineIdx].appliedCode = &codeCopy

						if idxPos == len(eligibleIndices)-1 {
							lines[lineIdx].itemDiscount += (disc - allocated)
						} else {
							share := math.Round(disc * (lines[lineIdx].lineGross / eligibleSubtotal))
							lines[lineIdx].itemDiscount += share
							allocated += share
						}
					}
					totalDiscount += disc
					appliedSummaries = append(appliedSummaries, appliedPromoSummary{
						Code:     promo.Code,
						Discount: disc,
					})
				}

			case "bogo_same":
				var bogoDisc float64
				for i, l := range lines {
					if l.isFreeGift || l.discountedBy {
						continue
					}
					if slices.Contains([]int64(promo.BuyProductIDs), int64(l.product.ID)) {
						bundleSize := promo.BuyMinQty + promo.GetQty
						if bundleSize > 0 {
							freeUnits := (l.qty / bundleSize) * promo.GetQty
							if freeUnits > 0 {
								disc := float64(freeUnits) * l.product.Price
								lines[i].discountedBy = true
								lines[i].itemDiscount += disc
								codeCopy := promo.Code
								lines[i].appliedCode = &codeCopy
								bogoDisc += disc
							}
						}
					}
				}
				if bogoDisc > 0 {
					totalDiscount += bogoDisc
					appliedSummaries = append(appliedSummaries, appliedPromoSummary{
						Code:     promo.Code,
						Discount: bogoDisc,
					})
				}

			case "choose_gift":
				// Hitung kuota hadiah berdasarkan item pemicu (Buy X)
				triggerQty := 0
				for _, l := range lines {
					if l.isFreeGift {
						continue
					}
					matchCat := len(promo.BuyCategories) == 0 || slices.Contains([]string(promo.BuyCategories), l.product.Category)
					matchBrand := len(promo.BuyBrands) == 0 || slices.Contains([]string(promo.BuyBrands), l.product.Brand)
					matchID := len(promo.BuyProductIDs) == 0 || slices.Contains([]int64(promo.BuyProductIDs), int64(l.product.ID))
					if matchCat && matchBrand && matchID {
						triggerQty += l.qty
					}
				}
				allowedFreeQuota := (triggerQty / promo.BuyMinQty) * promo.GetQty
				if allowedFreeQuota <= 0 {
					continue
				}

				var giftDisc float64
				claimed := 0
				for i, l := range lines {
					if !l.isFreeGift || l.discountedBy {
						continue
					}
					validCat := len(promo.GetCategories) == 0 || slices.Contains([]string(promo.GetCategories), l.product.Category)
					validID := len(promo.GetProductIDs) == 0 || slices.Contains([]int64(promo.GetProductIDs), int64(l.product.ID))
					if validCat && validID && claimed+l.qty <= allowedFreeQuota {
						claimed += l.qty
						lines[i].discountedBy = true
						lines[i].itemDiscount = l.lineGross
						codeCopy := promo.Code
						lines[i].appliedCode = &codeCopy
						giftDisc += l.lineGross
					}
				}
				if giftDisc > 0 {
					totalDiscount += giftDisc
					appliedSummaries = append(appliedSummaries, appliedPromoSummary{
						Code:     promo.Code,
						Discount: giftDisc,
					})
				}
			}
		}

		// Pastikan item free_gift yang tidak memenuhi syarat promo tidak lolos gratis
		for _, l := range lines {
			if l.isFreeGift && !l.discountedBy {
				return fmt.Errorf("item hadiah '%s' tidak memenuhi syarat promo aktif", l.product.Name)
			}
		}

		// 3. Susun OrderItems & kurangi stok produk
		var orderItems []domain.OrderItem
		for _, l := range lines {
			netLine := math.Max(0, l.lineGross-l.itemDiscount)
			orderItems = append(orderItems, domain.OrderItem{
				ProductID:       &l.product.ID,
				ProductName:     l.product.Name,
				ProductCategory: l.product.Category,
				UnitPrice:       l.product.Price,
				Quantity:        l.qty,
				ItemDiscount:    l.itemDiscount,
				Subtotal:        netLine,
				IsFreeGift:      l.isFreeGift,
				PromoCode:       l.appliedCode,
			})

			if err := tx.Model(&domain.Product{}).
				Where("id = ?", l.product.ID).
				Updates(map[string]interface{}{
					"stock":      gorm.Expr("stock - ?", l.qty),
					"sold_count": gorm.Expr("sold_count + ?", l.qty),
				}).Error; err != nil {
				return err
			}
		}

		appliedJSON, _ := json.Marshal(appliedSummaries)
		netTotal := math.Max(0, grossSubtotal-totalDiscount)
		orderCode := fmt.Sprintf("RSG-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)

		uid := user.ID
		order := &domain.Order{
			OrderCode:       orderCode,
			UserID:          &uid,
			CustomerName:    user.Name,
			SalesChannel:    "online",
			Subtotal:        grossSubtotal,
			DiscountAmount:  totalDiscount,
			NetTotal:        netTotal,
			AppliedPromos:   string(appliedJSON),
			Status:          "completed",
			Notes:           strings.TrimSpace(req.Notes),
			TransactionDate: time.Now(),
			Items:           orderItems,
		}

		if err := u.orderRepo.Create(tx, order); err != nil {
			return err
		}

		if err := u.cartRepo.ClearUserCart(tx, userID); err != nil {
			return err
		}

		createdOrder = order
		return nil
	})

	if err != nil {
		return nil, err
	}
	return createdOrder, nil
}

// Manager Operations: List, Create Manual Sale, Update, Delete, & Period Recap
func (u *OrderUsecase) ListAllOrders() ([]domain.Order, error) {
	return u.orderRepo.FindAll()
}

func (u *OrderUsecase) CreateManualSale(req domain.ManualSaleRequest) (*domain.Order, error) {
	if strings.TrimSpace(req.CustomerName) == "" {
		return nil, errors.New("nama pembeli wajib diisi")
	}
	if req.Subtotal < 0 || req.DiscountAmount < 0 {
		return nil, errors.New("nominal transaksi tidak valid")
	}

	txDate := time.Now()
	if req.TransactionDate != "" {
		if parsed, err := time.Parse("2006-01-02", req.TransactionDate); err == nil {
			txDate = parsed
		}
	}

	status := req.Status
	if status == "" {
		status = "completed"
	}

	units := req.Units
	if units < 1 {
		units = 1
	}

	summary := strings.TrimSpace(req.ItemsSummary)
	if summary == "" {
		summary = "Penjualan Offline Store"
	}

	netTotal := math.Max(0, req.Subtotal-req.DiscountAmount)
	orderCode := fmt.Sprintf("POS-%s-%04d", time.Now().Format("20060102"), time.Now().UnixNano()%10000)

	order := &domain.Order{
		OrderCode:       orderCode,
		CustomerName:    strings.TrimSpace(req.CustomerName),
		SalesChannel:    "offline_pos",
		Subtotal:        req.Subtotal,
		DiscountAmount:  req.DiscountAmount,
		NetTotal:        netTotal,
		AppliedPromos:   "[]",
		Status:          status,
		Notes:           summary,
		TransactionDate: txDate,
		Items: []domain.OrderItem{
			{
				ProductName:     summary,
				ProductCategory: "POS Manual",
				UnitPrice:       req.Subtotal / float64(units),
				Quantity:        units,
				ItemDiscount:    req.DiscountAmount,
				Subtotal:        netTotal,
			},
		},
	}

	if err := u.orderRepo.Create(nil, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (u *OrderUsecase) UpdateOrder(id uint, req domain.ManualSaleRequest) (*domain.Order, error) {
	order, err := u.orderRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("transaksi tidak ditemukan")
	}

	if req.CustomerName != "" {
		order.CustomerName = strings.TrimSpace(req.CustomerName)
	}
	if req.TransactionDate != "" {
		if parsed, err := time.Parse("2006-01-02", req.TransactionDate); err == nil {
			order.TransactionDate = parsed
		}
	}
	if req.Status != "" {
		order.Status = req.Status
	}
	if req.ItemsSummary != "" {
		order.Notes = strings.TrimSpace(req.ItemsSummary)
	}
	if req.Subtotal >= 0 {
		order.Subtotal = req.Subtotal
	}
	if req.DiscountAmount >= 0 {
		order.DiscountAmount = req.DiscountAmount
	}
	order.NetTotal = math.Max(0, order.Subtotal-order.DiscountAmount)

	if err := u.orderRepo.Update(order); err != nil {
		return nil, err
	}
	return order, nil
}

func (u *OrderUsecase) DeleteOrder(id uint) error {
	if _, err := u.orderRepo.FindByID(id); err != nil {
		return errors.New("transaksi tidak ditemukan")
	}
	return u.orderRepo.Delete(id)
}

func (u *OrderUsecase) GetSalesRecap(period string) ([]domain.SalesRecapRow, error) {
	return u.orderRepo.GetSalesRecap(period)
}
