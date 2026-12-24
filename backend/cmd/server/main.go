package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/Satrioz/yanti-store/internal/admin"
	"github.com/Satrioz/yanti-store/internal/config"
	"github.com/Satrioz/yanti-store/internal/db"
	"github.com/Satrioz/yanti-store/internal/handler"
	"github.com/Satrioz/yanti-store/internal/repository"
	"github.com/Satrioz/yanti-store/internal/service"
)

const usage = `Yanti Store server

  server                          jalankan server
  server passwd <username> <pw>   buat admin baru / ganti password admin
  server backup <file.db>         salin database ke file (aman saat server jalan)
`

func main() {
	cfg := config.Load()

	conn, err := db.Open(cfg.DBPath())
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if len(os.Args) > 1 {
		if err := runCommand(conn, os.Args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		return
	}

	if err := repository.Seed(conn); err != nil {
		log.Fatalf("seed: %v", err)
	}
	if err := serve(cfg, conn); err != nil {
		log.Fatal(err)
	}
}

func runCommand(conn *sql.DB, args []string) error {
	switch args[0] {
	case "passwd":
		if len(args) != 3 {
			return errors.New("pakai: server passwd <username> <password>")
		}
		return setPassword(conn, args[1], args[2])
	case "backup":
		if len(args) != 2 {
			return errors.New("pakai: server backup <file.db>")
		}
		if err := db.Backup(conn, args[1]); err != nil {
			return err
		}
		fmt.Println("Backup tersimpan di", args[1])
		return nil
	default:
		fmt.Print(usage)
		return nil
	}
}

func setPassword(conn *sql.DB, username, password string) error {
	if len(password) < service.MinPasswordLength {
		return fmt.Errorf("password minimal %d karakter", service.MinPasswordLength)
	}
	admins := repository.NewAdminRepository(conn)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	a, err := admins.FindByUsername(username)
	if err != nil {
		return err
	}
	if a == nil {
		if err := admins.Create(username, string(hash)); err != nil {
			return err
		}
		fmt.Println("Admin", username, "dibuat.")
		return nil
	}
	if err := admins.SetPassword(a.ID, string(hash)); err != nil {
		return err
	}
	if err := admins.DeleteSessionsFor(a.ID); err != nil {
		return err
	}
	fmt.Println("Password", username, "diganti. Semua sesi login lama dikeluarkan.")
	return nil
}

func serve(cfg *config.Config, conn *sql.DB) error {
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	mime.AddExtensionType(".woff2", "font/woff2")

	// Wire up layers: repository → service → handler
	productRepo := repository.NewProductRepository(conn)
	orderRepo := repository.NewOrderRepository(conn)
	storeRepo := repository.NewStoreRepository(conn)
	adminRepo := repository.NewAdminRepository(conn)

	catalogService := service.NewCatalogService(repository.NewCatalogRepository(conn))
	productService := service.NewProductService(productRepo, catalogService)
	orderService := service.NewOrderService(orderRepo, productRepo, storeRepo)
	storeService := service.NewStoreService(storeRepo, catalogService)
	authService := service.NewAuthService(adminRepo)
	imageService := service.NewImageService(cfg.UploadDir(), "/uploads")

	if created, err := authService.EnsureAdmin(cfg.AdminUsername, cfg.AdminPassword); err != nil {
		if cfg.AdminPassword != "" {
			return fmt.Errorf("create admin: %w", err)
		}
	} else if created {
		log.Printf("Akun admin %q dibuat dari ADMIN_PASSWORD.", cfg.AdminUsername)
	}
	if has, _ := authService.HasAdmin(); !has {
		log.Println("Belum ada akun admin: set ADMIN_PASSWORD lalu restart, atau jalankan `server passwd admin <password>`.")
	}

	productHandler := handler.NewProductHandler(productService)
	orderHandler := handler.NewOrderHandler(orderService, cfg.TrustProxy)
	storeHandler := handler.NewStoreHandler(storeService)
	webHandler := handler.NewWebHandler(cfg.FrontendDir, cfg.UploadDir(), cfg.PublicURL, productService, storeService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/products", productHandler.GetAll)
	mux.HandleFunc("GET /api/v1/products/{id}", productHandler.GetByID)
	mux.HandleFunc("GET /api/v1/store", storeHandler.Info)
	mux.HandleFunc("POST /api/v1/orders", orderHandler.Create)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := conn.Ping(); err != nil {
			http.Error(w, "db down", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})

	admin.New(admin.Config{
		Auth: authService, Products: productService, Orders: orderService, Store: storeService,
		Catalog: catalogService, Images: imageService,
		Backup: func() error {
			return db.Backup(conn, filepath.Join(cfg.BackupDir(),
				"sebelum-hapus-pesanan-"+time.Now().Format("2006-01-02-150405")+".db"))
		},
		SecureCookie: cfg.SecureCookies(), TrustProxy: cfg.TrustProxy,
	}).Register(mux)

	mux.HandleFunc("GET /produk/{id}", webHandler.ProductPage)
	mux.Handle("GET /uploads/", webHandler.Uploads())
	mux.Handle("GET /", webHandler.Static())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runJobs(ctx, cfg, conn, orderService)

	srv := &http.Server{
		Addr: ":" + cfg.Port,
		Handler: handler.WithLogging(handler.WithSecurityHeaders(
			handler.WithCORS(cfg.AllowedOrigin, mux))),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second, // photo uploads on slow connections
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	log.Printf("🕌 Yanti Store berjalan di http://localhost:%s  (admin: http://localhost:%s/admin/)", cfg.Port, cfg.Port)
	log.Printf("   database: %s · frontend: %s", cfg.DBPath(), cfg.FrontendDir)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	log.Println("Server berhenti.")
	return nil
}

// runJobs cancels expired pending orders every 10 minutes and backs up the
// database once a day.
func runJobs(ctx context.Context, cfg *config.Config, conn *sql.DB, orders service.OrderService) {
	keep, _ := strconv.Atoi(cfg.BackupKeep)
	cancelExpired := func() {
		if n, err := orders.CancelExpired(time.Now()); err != nil {
			log.Printf("auto-cancel: %v", err)
		} else if n > 0 {
			log.Printf("auto-cancel: %d pesanan kedaluwarsa dibatalkan, stok dikembalikan", n)
		}
	}
	backup := func() {
		name := filepath.Join(cfg.BackupDir(), "yanti-"+time.Now().Format("2006-01-02")+".db")
		if _, err := os.Stat(name); err == nil {
			return // already backed up today
		}
		if err := db.Backup(conn, name); err != nil {
			log.Printf("backup: %v", err)
			return
		}
		log.Printf("backup: %s", name)
		pruneBackups(cfg.BackupDir(), keep)
	}

	cancelExpired()
	backup()
	tick := time.NewTicker(10 * time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			cancelExpired()
			backup()
		}
	}
}

func pruneBackups(dir string, keep int) {
	if keep <= 0 {
		return
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "yanti-*.db"))
	sort.Strings(matches)
	for len(matches) > keep {
		if strings.HasPrefix(filepath.Base(matches[0]), "yanti-") {
			os.Remove(matches[0])
		}
		matches = matches[1:]
	}
}
