package middleware

import (
	"net/http"
	"rasangar-skate-project/internal/utils"

	"strings"

	"github.com/labstack/echo/v4"
)

// JWTAuth memvalidasi Bearer Token pada header Authorization
func JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			return utils.SendError(c, http.StatusUnauthorized, "Token autentikasi tidak ditemukan. Silakan login terlebih dahulu.")
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := utils.ParseToken(tokenStr)
		if err != nil {
			return utils.SendError(c, http.StatusUnauthorized, "Sesi login tidak valid atau telah berakhir.")
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)
		return next(c)
	}
}

// RequireRoles membatasi akses endpoint hanya untuk role tertentu (misal: admin, manager)
func RequireRoles(allowedRoles ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			role, _ := c.Get("user_role").(string)
			for _, allowed := range allowedRoles {
				if role == allowed {
					return next(c)
				}
			}
			return utils.SendError(c, http.StatusForbidden, "Anda tidak memiliki hak akses untuk fitur ini.")
		}
	}
}
