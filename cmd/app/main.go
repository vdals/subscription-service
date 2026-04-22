package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/vdals/subscription-service/internal/config"
	"github.com/vdals/subscription-service/internal/handler"
	"github.com/vdals/subscription-service/internal/logger"
	"github.com/vdals/subscription-service/internal/middleware"
	"github.com/vdals/subscription-service/internal/repository"
	"github.com/vdals/subscription-service/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	appLogger := logger.New(cfg.Log.Level)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.DB.URL)
	if err != nil {
		appLogger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		appLogger.Error("db ping failed", "err", err)
		os.Exit(1)
	}

	subscriptionRepository := repository.NewSubscriptionRepository(pool, appLogger)
	subscriptionService := service.NewSubscriptionService(subscriptionRepository, appLogger)
	subscriptionHandler := handler.NewSubscriptionHandler(subscriptionService)

	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Logging(appLogger))
	r.Use(chimiddleware.Recoverer)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	r.Get("/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusMovedPermanently)
	})
	r.Handle("/docs/*", http.StripPrefix("/docs/", http.FileServer(http.Dir("./docs"))))

	r.Route("/subscriptions", func(r chi.Router) {
		r.Post("/", subscriptionHandler.CreateSubscription)
		r.Get("/", subscriptionHandler.ListSubscriptions)
		r.Get("/total", subscriptionHandler.CalculateTotalSubscriptionsCost)
		r.Get("/{id}", subscriptionHandler.GetSubscriptionByID)
		r.Patch("/{id}", subscriptionHandler.UpdateSubscription)
		r.Delete("/{id}", subscriptionHandler.DeleteSubscription)
	})

	server := &http.Server{
		Addr:    ":" + cfg.App.Port,
		Handler: r,
	}

	appLogger.Info("server starting", "port", cfg.App.Port)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		appLogger.Error("server error", "err", err)
		os.Exit(1)
	}
}
