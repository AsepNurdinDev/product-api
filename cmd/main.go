package main

import (
	"product-api/internal/config"
	"product-api/internal/handler"
	"product-api/internal/middleware"
	"product-api/internal/repository"
	"product-api/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Koneksi Database
	db := config.ConnectDB()
	defer db.Close()

	// 2. Repository
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)

	// 3. Service
	userService := service.NewUserService(userRepo)
	productService := service.NewProductService(productRepo)

	// 4. Handler
	userHandler := handler.NewUserHandler(userService)
	productHandler := handler.NewProductHandler(productService)

	// 5. Router
	r := gin.Default()

	// === AUTH ROUTE ===
	auth := r.Group("/auth")
	auth.POST("/register", userHandler.Register)
	auth.POST("/login", userHandler.Login)

	// === PRODUCT ROUTE ===
	product := r.Group("/products")
	product.Use(middleware.JWTMiddleware()) // lindungi semua route product

	product.POST("/", productHandler.Create)
	product.GET("/", productHandler.GetAll)
	product.GET("/:id", productHandler.GetByID)
	product.PUT("/", productHandler.Update)
	product.DELETE("/:id", productHandler.Delete)

	// Run Server
	r.Run(":8080")
}
