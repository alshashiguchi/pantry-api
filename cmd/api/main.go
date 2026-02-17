package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alshashiguchi/pantry-api/internal/auth"
	"github.com/alshashiguchi/pantry-api/internal/config"
	"github.com/alshashiguchi/pantry-api/internal/database"
	"github.com/alshashiguchi/pantry-api/internal/handlers"
	"github.com/alshashiguchi/pantry-api/internal/middleware"
	"github.com/alshashiguchi/pantry-api/internal/notifications"
	"github.com/go-chi/chi/v5"
)

func main() {
	// ==================== 1. CONFIGURAÇÕES ====================
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Fatal("❌ DATABASE_URL é obrigatório")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("❌ JWT_SECRET é obrigatório")
	}

	// ==================== 2. BANCO DE DADOS ====================
	db, err := database.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("❌ Banco: %v", err)
	}
	defer db.Close()

	if err := db.RunMigrations(); err != nil {
		log.Fatalf("❌ Migrations: %v", err)
	}

	// ==================== 3. SERVIÇOS ====================
	jwtService := auth.NewJWTService(cfg.JWTSecret, cfg.JWTExpirationHours)
	expiryChecker := notifications.NewExpiryChecker(db.Pool, cfg.ExpiryWarningDays)

	// ==================== 4. HANDLERS ====================
	userHandler := handlers.NewUserHandler(db.Pool, jwtService)
	itemHandler := handlers.NewItemHandler(db.Pool)

	// ==================== 5. ROTAS ====================
	r := chi.NewRouter()
	r.Use(middleware.CORS)
	r.Use(middleware.Logger)

	// Health check — usado por load balancers e Kubernetes
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok","service":"pantry-api"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Rotas públicas (sem autenticação)
		r.Post("/auth/register", userHandler.Register)
		r.Post("/auth/login", userHandler.Login)

		// Rotas protegidas (JWT obrigatório)
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware(jwtService))

			r.Post("/items", itemHandler.Create)
			r.Get("/items", itemHandler.List)
			r.Get("/items/expiring", itemHandler.GetExpiring)
			r.Get("/items/{id}", itemHandler.GetByID)
			r.Patch("/items/{id}", itemHandler.Update)
			r.Delete("/items/{id}", itemHandler.Delete)
		})
	})

	// ==================== 6. NOTIFICAÇÃO BACKGROUND ====================
	expiryChecker.Start()

	// ==================== 7. SERVIDOR COM GRACEFUL SHUTDOWN ====================
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("🚀 Servidor rodando em http://localhost:%s", cfg.Port)
		log.Println("📖 Endpoints:")
		log.Println("   POST   /api/v1/auth/register")
		log.Println("   POST   /api/v1/auth/login")
		log.Println("   POST   /api/v1/items")
		log.Println("   GET    /api/v1/items")
		log.Println("   GET    /api/v1/items/expiring")
		log.Println("   GET    /api/v1/items/{id}")
		log.Println("   PATCH  /api/v1/items/{id}")
		log.Println("   DELETE /api/v1/items/{id}")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Servidor: %v", err)
		}
	}()

	// Espera Ctrl+C ou kill
	sig := <-quit
	log.Printf("⏳ Recebido sinal %s. Encerrando...", sig)

	// Graceful shutdown: espera requests em andamento (máx 30s)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	expiryChecker.Stop()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Erro no shutdown: %v", err)
	}
	log.Println("✅ Servidor encerrado com sucesso")
}
