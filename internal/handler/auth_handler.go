package handler

import (
	"net/http"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authUC *usecase.AuthUsecase
}

func NewAuthHandler(authUC *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUC: authUC}
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req domain.LoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format request login tidak valid")
	}

	token, user, err := h.authUC.Login(req)
	if err != nil {
		return utils.SendError(c, http.StatusUnauthorized, err.Error())
	}

	return utils.SendSuccess(c, http.StatusOK, "Login berhasil", map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req domain.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Format request registrasi tidak valid")
	}

	token, user, err := h.authUC.Register(req)
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, err.Error())
	}

	return utils.SendSuccess(c, http.StatusCreated, "Registrasi berhasil", map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) Me(c echo.Context) error {
	userID, _ := c.Get("user_id").(uint)
	user, err := h.authUC.GetProfile(userID)
	if err != nil {
		return utils.SendError(c, http.StatusNotFound, "Profil pengguna tidak ditemukan")
	}
	return utils.SendSuccess(c, http.StatusOK, "Profil pengguna", user)
}
