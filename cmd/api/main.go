package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	checkouthttp "checkout-core-api/internal/checkout/adapters/http"
	"checkout-core-api/internal/checkout/adapters/postgres"
	"checkout-core-api/internal/checkout/application/commands"
	"checkout-core-api/internal/checkout/application/queries"
	"checkout-core-api/internal/platform/config"
	platformdb "checkout-core-api/internal/platform/database"
)

func main() {
	if err := config.LoadDotEnv(".env"); err != nil && !os.IsNotExist(err) {
		slog.Error("load .env", "error", err)
		os.Exit(1)
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbConfig, err := config.DatabaseFromURL(os.Getenv("DB_URL"))
	if err != nil {
		logger.Error("invalid DB_URL", "error", err)
		os.Exit(1)
	}
	db, err := platformdb.Open(context.Background(), dbConfig)
	if err != nil {
		logger.Error("database startup failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := platformdb.Migrate(context.Background(), db, dbConfig.Driver); err != nil {
		logger.Error("database schema setup failed", "error", err)
		os.Exit(1)
	}
	repo := postgres.NewRepository(db, dbConfig.Driver)
	api := checkouthttp.NewServer(commands.NewCreateCheckout(repo), queries.NewGetCheckout(repo), queries.NewListCheckouts(repo), repo)
	api.SetReadinessCheck(db.PingContext)
	server := &http.Server{Addr: "0.0.0.0:" + port, Handler: api, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			logger.Error("shutdown", "error", err)
		}
	}()
	logger.Info("starting API", "address", server.Addr, "database_driver", dbConfig.Driver)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server", "error", err)
		os.Exit(1)
	}
}
