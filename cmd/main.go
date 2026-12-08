package main

import (
	"log"
	"net/http"
	"os"
	"rasangar-skate-project/internal/config"
	"rasangar-skate-project/internal/domain"
	"rasangar-skate-project/internal/handler"
	"rasangar-skate-project/internal/middleware"
	"rasangar-skate-project/internal/repository"
	"rasangar-skate-project/internal/usecase"
	"rasangar-skate-project/internal/utils"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"gorm.io/gorm"
)

func main() {
	// 1. Load konfigurasi .env
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment variables sistem")
	}

	// 2. Koneksi ke PostgreSQL (rasangar_skate_db)
	db := config.InitDB()

	// Pastikan akun default manager dari SQL seed memiliki hash password yang siap dipakai login
	ensureDefaultAccounts(db)

	// 3. Inisialisasi Layer Repository
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	promoRepo := repository.NewPromoRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// 4. Inisialisasi Layer Usecase (Business Logic)
	authUC := usecase.NewAuthUsecase(userRepo)
	productUC := usecase.NewProductUsecase(productRepo)
	promoUC := usecase.NewPromoUsecase(promoRepo)
	cartUC := usecase.NewCartUsecase(cartRepo, productRepo)
	orderUC := usecase.NewOrderUsecase(orderRepo, cartRepo, promoRepo, userRepo)

	// 5. Inisialisasi Layer Handler (HTTP Controllers)
	authHandler := handler.NewAuthHandler(authUC)
	productHandler := handler.NewProductHandler(productUC)
	promoHandler := handler.NewPromoHandler(promoUC)
	cartHandler := handler.NewCartHandler(cartUC)
	orderHandler := handler.NewOrderHandler(orderUC)
	managerHandler := handler.NewManagerHandler(orderUC, authUC)
	uploadHandler := handler.NewUploadHandler()

	// 6. Setup Echo Web Server & Middleware
	e := echo.New()
	e.HideBanner = true
	e.Use(echoMiddleware.Logger())
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	// Serve file foto produk hasil upload WebP secara statis
	_ = os.MkdirAll("uploads/products", os.ModePerm)
	e.Static("/uploads", "uploads")

	// Health check endpoint
	e.GET("/health", func(c echo.Context) error {
		return utils.SendSuccess(c, http.StatusOK, "Rasangar 'SKATE' Project API is running", nil)
	})

	// 7. Routing API v1
	api := e.Group("/api/v1")

	// --- Public Routes (Tanpa Login) ---
	api.POST("/auth/login", authHandler.Login)
	api.POST("/auth/register", authHandler.Register)
	api.GET("/products", productHandler.List)
	api.GET("/products/:id", productHandler.GetByID)
	api.GET("/promos", promoHandler.ListActive)

	// --- Protected Routes (Wajib JWT Login: Customer, Admin, Manager) ---
	authGroup := api.Group("", middleware.JWTAuth)
	authGroup.GET("/auth/me", authHandler.Me)

	// Keranjang & Checkout User
	authGroup.GET("/cart", cartHandler.GetCart)
	authGroup.POST("/cart", cartHandler.AddItem)
	authGroup.PUT("/cart/:productId", cartHandler.UpdateQuantity)
	authGroup.DELETE("/cart/:productId", cartHandler.RemoveItem)
	authGroup.POST("/orders/checkout", orderHandler.Checkout)

	// --- Admin & Manager Routes (CRUD Produk, Multi-Promo, Upload WebP) ---
	adminGroup := authGroup.Group("", middleware.RequireRoles("admin", "manager"))
	adminGroup.POST("/upload", uploadHandler.UploadProductImage)

	adminGroup.POST("/products", productHandler.Create)
	adminGroup.PUT("/products/:id", productHandler.Update)
	adminGroup.DELETE("/products/:id", productHandler.Delete)

	adminGroup.GET("/promos/all", promoHandler.ListAll)
	adminGroup.POST("/promos", promoHandler.Create)
	adminGroup.PUT("/promos/:id", promoHandler.Update)
	adminGroup.PATCH("/promos/:id/toggle", promoHandler.ToggleActive)
	adminGroup.DELETE("/promos/:id", promoHandler.Delete)

	// --- Manager Only Routes (Penghitungan Penjualan, Rekapan, Karyawan Admin, User Pembeli) ---
	managerGroup := authGroup.Group("/manager", middleware.RequireRoles("manager"))
	managerGroup.GET("/sales", managerHandler.ListSales)
	managerGroup.POST("/sales", managerHandler.CreateManualSale)
	managerGroup.PUT("/sales/:id", managerHandler.UpdateSale)
	managerGroup.DELETE("/sales/:id", managerHandler.DeleteSale)
	managerGroup.GET("/sales/recap", managerHandler.GetSalesRecap)

	managerGroup.GET("/employees", managerHandler.ListEmployees)
	managerGroup.POST("/employees", managerHandler.CreateEmployee)
	managerGroup.PUT("/employees/:id", managerHandler.UpdateEmployee)
	managerGroup.DELETE("/employees/:id", managerHandler.DeleteEmployee)

	managerGroup.GET("/customers", managerHandler.ListCustomers)
	managerGroup.POST("/customers", managerHandler.CreateCustomer)
	managerGroup.PUT("/customers/:id", managerHandler.UpdateCustomer)
	managerGroup.DELETE("/customers/:id", managerHandler.DeleteCustomer)

	// 8. Jalankan Server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server Rasangar 'SKATE' berjalan di http://localhost:%s", port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}

// ensureDefaultAccounts menyelaraskan hash password akun awal dari SQL seed menggunakan konfigurasi .env
func ensureDefaultAccounts(db *gorm.DB) {
	defaultPassword := os.Getenv("DEFAULT_ACCOUNT_PASSWORD")
	if defaultPassword == "" {
		return
	}

	placeholderHash := "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
	validHash, err := utils.HashPassword(defaultPassword)
	if err != nil {
		return
	}

	db.Model(&domain.User{}).
		Where("password_hash = ?", placeholderHash).
		Update("password_hash", validHash)
}
