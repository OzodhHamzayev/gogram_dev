package config


import (
	"errors"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DB  *DB
	App *App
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
	ShutdownTimeout time.Duration
}

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}
}

func Load() (*Config, error) {
	var errs []error


	timeout, err := time.ParseDuration(Getenv("APP_TIME_DURATION", "30s"))
	if  err != nil {
		errs = append(errs, err)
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
