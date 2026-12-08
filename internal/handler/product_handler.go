package handler

import (
	"net/http"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"strconv"

	"github.com/labstack/echo/v4"
)

type ProductHandler struct {
	productUC *usecase.ProductUsecase
}

func NewProductHandler(productUC *usecase.ProductUsecase) *ProductHandler {
	return &ProductHandler{productUC: productUC}
}

func (h *ProductHandler) List(c echo.Context) error {
	minPrice, _ := strconv.ParseFloat(c.QueryParam("min_price"), 64)
	maxPrice, _ := strconv.ParseFloat(c.QueryParam("max_price"), 64)

	filter := domain.ProductFilter{
		Category: c.QueryParam("category"),
		Brand:    c.QueryParam("brand"),
		Search:   c.QueryParam("search"),
		MinPrice: minPrice,
		MaxPrice: maxPrice,
		Sort:     c.QueryParam("sort"),
	}

	products, err := h.productUC.List(filter)
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Daftar produk", products)
}

func (h *ProductHandler) GetByID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID produk tidak valid")
	}
	product, err := h.productUC.GetByID(uint(id))
	if err != nil {
		return utils.SendError(c, http.StatusNotFound, "Produk tidak ditemukan")
	}
	return utils.SendSuccess(c, http.StatusOK, "Detail produk", product)
}

func (h *ProductHandler) Create(c echo.Context) error {
	var req domain.ProductUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data produk tidak valid")
	}
	product, err := h.productUC.Create(req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusCreated, "Produk berhasil ditambahkan", product)
}

func (h *ProductHandler) Update(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID produk tidak valid")
	}
	var req domain.ProductUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data produk tidak valid")
	}
	product, err := h.productUC.Update(uint(id), req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Produk berhasil diperbarui", product)
}

func (h *ProductHandler) Delete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID produk tidak valid")
	}
	if err := h.productUC.Delete(uint(id)); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Produk berhasil dihapus", nil)
}
