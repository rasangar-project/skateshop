package handler

import (
	"net/http"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"strconv"

	"github.com/labstack/echo/v4"
)

type CartHandler struct {
	cartUC *usecase.CartUsecase
}

func NewCartHandler(cartUC *usecase.CartUsecase) *CartHandler {
	return &CartHandler{cartUC: cartUC}
}

func (h *CartHandler) GetCart(c echo.Context) error {
	userID, _ := c.Get("user_id").(uint)
	items, err := h.cartUC.GetUserCart(userID)
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Keranjang belanja", items)
}

func (h *CartHandler) AddItem(c echo.Context) error {
	userID, _ := c.Get("user_id").(uint)
	var req domain.AddToCartRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format request keranjang tidak valid")
	}
	if err := h.cartUC.AddItem(userID, req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	items, _ := h.cartUC.GetUserCart(userID)
	return utils.SendSuccess(c, http.StatusOK, "Item ditambahkan ke keranjang", items)
}

func (h *CartHandler) UpdateQuantity(c echo.Context) error {
	userID, _ := c.Get("user_id").(uint)
	prodID, err := strconv.Atoi(c.Param("productId"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID produk tidak valid")
	}

	var req domain.UpdateCartQtyRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format update keranjang tidak valid")
	}

	if err := h.cartUC.UpdateQuantity(userID, uint(prodID), req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	items, _ := h.cartUC.GetUserCart(userID)
	return utils.SendSuccess(c, http.StatusOK, "Keranjang diperbarui", items)
}

func (h *CartHandler) RemoveItem(c echo.Context) error {
	userID, _ := c.Get("user_id").(uint)
	prodID, err := strconv.Atoi(c.Param("productId"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID produk tidak valid")
	}
	isGift := c.QueryParam("is_free_gift") == "true"

	if err := h.cartUC.RemoveItem(userID, uint(prodID), isGift); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	items, _ := h.cartUC.GetUserCart(userID)
	return utils.SendSuccess(c, http.StatusOK, "Item dihapus dari keranjang", items)
}
