package handler

import (
	"net/http"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"github.com/labstack/echo/v4"
)

type OrderHandler struct {
	orderUC *usecase.OrderUsecase
}

func NewOrderHandler(orderUC *usecase.OrderUsecase) *OrderHandler {
	return &OrderHandler{orderUC: orderUC}
}

func (h *OrderHandler) Checkout(c echo.Context) error {
	userID, _ := c.Get("user_id").(uint)
	var req domain.CheckoutRequest
	_ = c.Bind(&req)

	order, err := h.orderUC.Checkout(userID, req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusCreated, "Checkout berhasil diproses", order)
}
