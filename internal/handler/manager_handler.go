package handler

import (
	"net/http"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"strconv"

	"github.com/labstack/echo/v4"
)

type ManagerHandler struct {
	orderUC *usecase.OrderUsecase
	authUC  *usecase.AuthUsecase
}

func NewManagerHandler(orderUC *usecase.OrderUsecase, authUC *usecase.AuthUsecase) *ManagerHandler {
	return &ManagerHandler{orderUC: orderUC, authUC: authUC}
}

// --- 1. Penghitungan Penjualan & CRUD Transaksi ---
func (h *ManagerHandler) ListSales(c echo.Context) error {
	orders, err := h.orderUC.ListAllOrders()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Daftar transaksi penjualan", orders)
}

func (h *ManagerHandler) CreateManualSale(c echo.Context) error {
	var req domain.ManualSaleRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data transaksi tidak valid")
	}
	order, err := h.orderUC.CreateManualSale(req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusCreated, "Transaksi berhasil dicatat", order)
}

func (h *ManagerHandler) UpdateSale(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID transaksi tidak valid")
	}
	var req domain.ManualSaleRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data transaksi tidak valid")
	}
	order, err := h.orderUC.UpdateOrder(uint(id), req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Transaksi berhasil diperbarui", order)
}

func (h *ManagerHandler) DeleteSale(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID transaksi tidak valid")
	}
	if err := h.orderUC.DeleteOrder(uint(id)); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Transaksi berhasil dihapus", nil)
}

// --- 2. Rekapan Penjualan Harian, Bulanan, Tahunan ---
func (h *ManagerHandler) GetSalesRecap(c echo.Context) error {
	period := c.QueryParam("period")
	if period == "" {
		period = "monthly"
	}
	recap, err := h.orderUC.GetSalesRecap(period)
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Rekapan penjualan "+period, recap)
}

// --- 3. CRUD Karyawan (Admin) ---
func (h *ManagerHandler) ListEmployees(c echo.Context) error {
	emps, err := h.authUC.ListEmployees()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Daftar karyawan admin", emps)
}

func (h *ManagerHandler) CreateEmployee(c echo.Context) error {
	var req domain.StaffUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data karyawan tidak valid")
	}
	emp, err := h.authUC.CreateEmployee(req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusCreated, "Karyawan admin berhasil ditambahkan", emp)
}

func (h *ManagerHandler) UpdateEmployee(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID karyawan tidak valid")
	}
	var req domain.StaffUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data karyawan tidak valid")
	}
	emp, err := h.authUC.UpdateEmployee(uint(id), req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Data karyawan berhasil diperbarui", emp)
}

func (h *ManagerHandler) DeleteEmployee(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID karyawan tidak valid")
	}
	if err := h.authUC.DeleteEmployee(uint(id)); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Karyawan berhasil dihapus", nil)
}

// --- 4. CRUD User (Pembeli) ---
func (h *ManagerHandler) ListCustomers(c echo.Context) error {
	customers, err := h.authUC.ListCustomers()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Daftar user pembeli", customers)
}

func (h *ManagerHandler) CreateCustomer(c echo.Context) error {
	var req domain.CustomerUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data pembeli tidak valid")
	}
	cust, err := h.authUC.CreateCustomer(req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusCreated, "User pembeli berhasil ditambahkan", cust)
}

func (h *ManagerHandler) UpdateCustomer(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID pembeli tidak valid")
	}
	var req domain.CustomerUpsertRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format data pembeli tidak valid")
	}
	cust, err := h.authUC.UpdateCustomer(uint(id), req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "Data pembeli berhasil diperbarui", cust)
}

func (h *ManagerHandler) DeleteCustomer(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "ID pembeli tidak valid")
	}
	if err := h.authUC.DeleteCustomer(uint(id)); err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}
	return utils.SendSuccess(c, http.StatusOK, "User pembeli berhasil dihapus", nil)
}
