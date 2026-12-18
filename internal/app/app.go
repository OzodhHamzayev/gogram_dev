package app

import (
	"context"
	"fmt"
	"gogram/internal/auth"
	"gogram/internal/config"
	"gogram/internal/middleware"
	"gogram/internal/platform/postgres"
	"gogram/internal/routes"
	"gogram/internal/user"
	"log/slog"
	"net/http"
	"net/url"
	"time"
)

func Run(ctx context.Context, cfg config.Config, log *slog.Logger) error {

	pool, err := postgres.Connect(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()

	googleClient := &auth.GoogleClient{
		ClientID:     cfg.GoogleOauth.GoogleClientID,
		RedirectURL:  cfg.GoogleOauth.GoogleRedirectURL,
		ClientSecret: cfg.GoogleOauth.GoogleClientSecret,
	}
	sessions := auth.NewSessionRepository(pool)
	h := &auth.Handler{
		GoogleOAuth:       googleClient,
		OAuthAccounts:     auth.NewOAuthRepository(pool),
		Users:             user.NewService(user.NewRepository(pool)),
		Sessions:          sessions,
		GoogleRedirectURL: cfg.GoogleOauth.GoogleRedirectURL,
		FrontendURL:       cfg.App.FrontendURL,
		CookieSecure:      cfg.Cookie.Secure,
	}
	requireAuth := middleware.RequireAuth(sessions, h.ClearSessionCookie)
	mux := routes.SetupRoutes(h, requireAuth)
	mux.HandleFunc("GET /health", healthHandler(pool))

	srv := &http.Server{
		Addr:              cfg.App.Host + ":" + cfg.App.Port,
		Handler:           middleware.CORS(frontendOrigin(cfg.App.FrontendURL), middleware.RequireSameOrigin(cfg.App.FrontendURL)(mux)),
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
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-errCh:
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

func frontendOrigin(frontendURL string) string {
	u, err := url.Parse(frontendURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}
