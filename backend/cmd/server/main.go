package main

import (
	"log"
	"net/http"
	"time"

	"github.com/Satrioz/yanti-store/internal/config"
	"github.com/Satrioz/yanti-store/internal/handler"
	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

func main() {
	cfg := config.Load()

	// Wire up layers: repository → service → handler
	productRepo := repository.NewProductRepository()
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	orderRepo := repository.NewOrderRepository()
	orderService := service.NewOrderService(orderRepo, productRepo)
	orderHandler := handler.NewOrderHandler(orderService)

	// Router (method + path patterns need Go 1.22+)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAll)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetByID)
	mux.HandleFunc("POST /api/v1/orders", orderHandler.Create)

	// Reading an order exposes customer data, so it is admin-only.
	if cfg.AdminToken != "" {
		mux.HandleFunc("GET /api/v1/orders/{id}",
			handler.RequireToken(cfg.AdminToken, orderHandler.GetByID))
	} else {
		log.Println("ADMIN_TOKEN not set: GET /api/v1/orders/{id} is disabled")
	}
	if cfg.AllowedOrigin == "*" {
		log.Println("ALLOWED_ORIGIN not set: CORS allows any origin (fine for local dev only)")
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.WithCORS(cfg.AllowedOrigin, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	log.Printf("🕌 Yanti Store API running on http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
