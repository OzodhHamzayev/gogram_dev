package app

import (
	"context"
	"fmt"
	"gogram/internal/auth"
	"gogram/internal/chat"
	"gogram/internal/config"
	"gogram/internal/middleware"
	"gogram/internal/otp"
	"gogram/internal/platform/postgres"
	"gogram/internal/platform/redis"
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

	redisPool, err := redis.Connect(ctx, cfg)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}
	defer redisPool.Close()

	// TUZATILDI: mailer va store handlerdan oldin yaratiladi, chunki handlerga store kerak.
	smtpMailer := otp.NewSMTPMailer(*cfg.SMTP)
	store, err := otp.NewStore(redisPool, smtpMailer, cfg.OTP.Secret)
	if err != nil {
		return fmt.Errorf("create otp store: %w", err)
	}

	googleClient := &auth.GoogleClient{
		ClientID:     cfg.GoogleOauth.GoogleClientID,
		RedirectURL:  cfg.GoogleOauth.GoogleRedirectURL,
		ClientSecret: cfg.GoogleOauth.GoogleClientSecret,
	}
	sessions := auth.NewSessionRepository(pool)
	userService := user.NewService(user.NewRepository(pool))
	h := &auth.Handler{
		GoogleOAuth:       googleClient,
		OAuthAccounts:     auth.NewOAuthRepository(pool),
		Users:             userService,
		Sessions:          sessions,
		GoogleRedirectURL: cfg.GoogleOauth.GoogleRedirectURL,
		FrontendURL:       cfg.App.FrontendURL,
		CookieSecure:      cfg.Cookie.Secure,
		OTP:               store,
	}

	requireAuth := middleware.RequireAuth(sessions, h.ClearSessionCookie)
	users := chat.NewChatUser(chat.NewChatService(chat.NewChatRepository(pool)))
	mux := routes.SetupRoutes(h, users, user.NewHandler(userService), requireAuth)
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
