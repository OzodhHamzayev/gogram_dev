package config

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DB          *DB
	App         *App
	GoogleOauth *GoogleOauth
	Cookie      *Cookie
	Redis       *Redis
	SMTP        *SMTP
	OTP         *OTP
}

type DB struct {
	Name     string
	Host     string
	Port     string
	Password string
	Username string
}

type Redis struct {
	Addr     string
	Password string
}

type SMTP struct {
	Host     string
	Port     string
	Password string
	Username string
	From     string
}

type OTP struct {
	Secret string
}

type App struct {
	Name            string
	Port            string
	Host            string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	FrontendURL     string
	Env             string
}

type GoogleOauth struct {
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
}

type Cookie struct {
	Secure bool
}

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
}

func Load() (*Config, error) {

	var errs []error
	var level slog.Level

	timeout, err := time.ParseDuration(Getenv("APP_TIME_DURATION", "30s"))
	if err != nil {
		errs = append(errs, err)
	}

	logLevel := Getenv("LOG_LEVEL", "info")

	if err := level.UnmarshalText([]byte(logLevel)); err != nil {
		errs = append(errs, fmt.Errorf("invalid LOG_LEVEL: %w", err))
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	env := Getenv("APP_ENV", "development")

	secure := env == "production"
	if v, ok := os.LookupEnv("COOKIE_SECURE"); ok && v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("invalid COOKIE_SECURE: %w", err))
		} else {
			secure = b
		}
	}

	if env == "production" && !secure {
		errs = append(errs, errors.New("COOKIE_SECURE must be true when APP_ENV=production"))
	}

	cfg := &Config{
		DB: &DB{
			Name:     Getenv("DB_NAME", "postgres"),
			Host:     Getenv("DB_HOST", "localhost"),
			Port:     Getenv("DB_PORT", "5432"),
			Password: Getenv("DB_PASSWORD", ""),
			Username: Getenv("DB_USERNAME", "user"),
		},
		App: &App{
			Name:            Getenv("APP_NAME", "GoGram"),
			Env:             env,
			LogLevel:        level,
			Host:            Getenv("APP_HOST", "localhost"),
			Port:            Getenv("APP_PORT", "8080"),
			ShutdownTimeout: timeout,
			FrontendURL:     Getenv("FRONTEND_URL", "http://127.0.0.1:5173"),
		},
		GoogleOauth: &GoogleOauth{
			GoogleClientID:     Getenv("GOOGLE_CLIENT_ID", ""),
			GoogleClientSecret: Getenv("GOOGLE_CLIENT_SECRET", ""),
			GoogleRedirectURL:  Getenv("GOOGLE_REDIRECT_URL", "http://127.0.0.1:8080/auth/google/callback"),
		},
		Cookie: &Cookie{
			Secure: secure,
		},
		Redis: &Redis{
			Addr:     Getenv("REDIS_ADDR", "localhost:6379"),
			Password: Getenv("REDIS_PASSWORD", ""),
		},
		SMTP: &SMTP{
			Host:     Getenv("SMTP_HOST", ""),
			Port:     Getenv("SMTP_PORT", ""),
			Password: Getenv("SMTP_PASSWORD", ""),
			Username: Getenv("SMTP_USERNAME", ""),
			From:     Getenv("SMTP_FROM", ""),
		},
		OTP: &OTP{
			Secret: Getenv("OTP_SECRET", ""),
		},
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	return cfg, nil
}

func Getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
