package config

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DB  		*DB
	App 		*App
	GoogleOauth *GoogleOauth
}

type DB struct {
	Name     string
	Host     string
	Port     string
	Password string
	Username string
}
type App struct {
	Name            string
	Port            string
	Host            string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	FrontendURL     string
}


type GoogleOauth struct {
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURL  string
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
	if  err != nil {
		errs = append(errs, err)
	}

	logLevel := Getenv("LOG_LEVEL", "info")

	if err := level.UnmarshalText([]byte(logLevel)); err != nil {
		errs = append(errs, fmt.Errorf("invalid LOG_LEVEL: %w", err))
	}

	if err := errors.Join(errs...); err != nil {
		return nil, err
	}

	cfg := &Config{
		DB: &DB{
			Name: Getenv("DB_NAME", "postgres"),
			Host: Getenv("DB_HOST", "localhost"),
			Port: Getenv("DB_PORT", "5432"),
			Password: Getenv("DB_PASSWORD", ""),
			Username: Getenv("DB_USERNAME", "user"),
		},
		App: &App{
			Name: Getenv("APP_NAME", "GoGram"),
			Host: Getenv("APP_HOST", "localhost"),
			Port: Getenv("APP_PORT", "8080"),
			ShutdownTimeout: timeout,
			FrontendURL: Getenv("FRONTEND_URL", "http://127.0.0.1:5173"),
		},
		GoogleOauth: &GoogleOauth{
			GoogleClientID: Getenv("GOOGLE_CLIENT_ID", ""),
			GoogleClientSecret: Getenv("GOOGLE_CLIENT_SECRET", ""),
			GoogleRedirectURL: Getenv("GOOGLE_REDIRECT_URL","http://127.0.0.1:8080/auth/google/callback"),
		},
	}

	if  err := errors.Join(errs...); err != nil {
		return &Config{}, err
	}

	return cfg, nil
}

func Getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
