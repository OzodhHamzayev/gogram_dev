package app

import (
	"context"
	"fmt"
	"gogram/internal/config"
	"gogram/internal/handler"
	"gogram/internal/platform/postgres"
	"gogram/internal/routes"
	"gogram/internal/service"
	"log/slog"
	"net/http"
	"time"
)


func Run(ctx context.Context, cfg config.Config, log *slog.Logger) error {

	pool, err := postgres.Connect(ctx)
	if err != nil {
		return err
	}
	defer pool.Close()

	googleService := &service.GoogleOAuthService{
		ClientID: cfg.GoogleOauth.GoogleClientID,
		RedirectURL: cfg.GoogleOauth.GoogleRedirectURL,
		ClientSecret: cfg.GoogleOauth.GoogleClientSecret,
	}
    h := &handler.Handler{
        GoogleOAuth: googleService,
        GoogleRedirectURL: cfg.GoogleOauth.GoogleRedirectURL,
    }
	mux := routes.SetupRoutes(h)
	mux.HandleFunc("GET /health", healthHandler(pool))

	srv := &http.Server{
		Addr: cfg.App.Host + ":" +  cfg.App.Port,
		Handler: mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server started", "addr", cfg.App.Host+":"+cfg.App.Port)
		err := srv.ListenAndServe()
		if err != nil {
			errCh <- err
		}
	}()

	select {
	case <- ctx.Done():
		log.Info("shutdown signal received")
	case err := <- errCh:
		return fmt.Errorf("http server %w", err)
	}
	 
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()
	
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("server stopped gracefully")
	return nil
}