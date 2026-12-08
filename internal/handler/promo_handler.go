package handler

import (
	"net/http"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"strconv"

	"github.com/labstack/echo/v4"
)

type PromoHandler struct {
	promoUC *usecase.PromoUsecase
}

func NewPromoHandler(promoUC *usecase.PromoUsecase) *PromoHandler {
	return &PromoHandler{promoUC: promoUC}
}

func (h *PromoHandler) ListActive(c echo.Context) error {
	promos, err := h.promoUC.ListActive()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Daftar promo aktif", promos)
}

func (h *PromoHandler) ListAll(c echo.Context) error {
	promos, err := h.promoUC.ListAll()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Semua daftar promo", promos)
}

func (h *PromoHandler) Create(c echo.Context) error {
	var req domain.PromoUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data promo tidak valid")
	}
	promo, err := h.promoUC.Create(req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusCreated, "Promo berhasil dibuat", promo)
}

func (h *PromoHandler) Update(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID promo tidak valid")
	}
	var req domain.PromoUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data promo tidak valid")
	}
	promo, err := h.promoUC.Update(uint(id), req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Promo berhasil diperbarui", promo)
}

func (h *PromoHandler) ToggleActive(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID promo tidak valid")
	}
	promo, err := h.promoUC.ToggleActive(uint(id))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Status promo berhasil diubah", promo)
}

func (h *PromoHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID promo tidak valid")
	}
	if err := h.promoUC.Delete(uint(id)); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Promo berhasil dihapus", nil)
}
