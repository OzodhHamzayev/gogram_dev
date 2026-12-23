package otp

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	codeTTL      = 3 * time.Minute
	coolDown     = 60 * time.Second
	maxAttempts  = 5
	hourlyWindow = time.Hour
	maxPerHour   = 5
)

var (
	ErrTooSoon         = errors.New("code requested too often")
	ErrInvalidCode     = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many attempts")
	ErrInvalidEmail    = errors.New("invalid email")
)

type Store struct {
	rdb    *redis.Client
	mailer Mailer
	secret []byte
}

func NewStore(rdb *redis.Client, mailer Mailer, secret string) (*Store, error) {
	if secret == "" {
		return nil, errors.New("OTP_SECRET is required")
	}
	return &Store{rdb: rdb, mailer: mailer, secret: []byte(secret)}, nil
}

func codeKey(email string) string {
	return "otp:code:" + email
}

func attemptsKey(email string) string {
	return "otp:attempts:" + email
}

func cooldownKey(email string) string {
	return "otp:cooldown:" + email
}

func hourlyKey(email string) string {
	return "otp:hourly:" + email
}

func generateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))

	addr, err := mail.ParseAddress(email)

	if err != nil || addr.Address != email {
		return "", ErrInvalidEmail
	}

	return addr.Address, nil
}

func HashOTP(code string, secretKey []byte) string {
	mac := hmac.New(sha256.New, secretKey)
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil))
}
