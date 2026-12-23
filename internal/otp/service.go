package otp

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"

	"github.com/redis/go-redis/v9"
)

func (s *Store) Start(ctx context.Context, rawEmail string) error {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return err
	}

	ok, err := s.rdb.SetNX(ctx, cooldownKey(email), 1, coolDown).Result()
	if err != nil {
		return fmt.Errorf("set cooldown: %w", err)
	}
	if !ok {
		return ErrTooSoon
	}

	var sent *redis.IntCmd
	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		sent = p.Incr(ctx, hourlyKey(email))
		p.ExpireNX(ctx, hourlyKey(email), hourlyWindow)
		return nil
	})
	if err != nil {
		return fmt.Errorf("count hourly codes: %w", err)
	}
	if sent.Val() > maxPerHour {
		return ErrTooSoon
	}

	code, err := generateCode()
	if err != nil {
		return err
	}

	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.Set(ctx, codeKey(email), HashOTP(code, s.secret), codeTTL)
		p.Del(ctx, attemptsKey(email))
		return nil
	})
	if err != nil {
		return fmt.Errorf("save code: %w", err)
	}

	if err := s.mailer.SendCode(ctx, email, code); err != nil {
		delErr := s.rdb.Del(context.WithoutCancel(ctx), codeKey(email), cooldownKey(email)).Err()
		return errors.Join(err, delErr)
	}
	return nil
}

func (s *Store) Verify(ctx context.Context, rawEmail, code string) (string, error) {
	email, err := NormalizeEmail(rawEmail)
	if err != nil {
		return "", err
	}

	if len(code) != 6 {
		return "", ErrInvalidCode
	}

	var attempts *redis.IntCmd
	_, err = s.rdb.TxPipelined(ctx, func(p redis.Pipeliner) error {
		attempts = p.Incr(ctx, attemptsKey(email))
		p.Expire(ctx, attemptsKey(email), codeTTL)
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("count attempt: %w", err)
	}
	if attempts.Val() > maxAttempts {
		return "", ErrTooManyAttempts
	}

	stored, err := s.rdb.Get(ctx, codeKey(email)).Result()
	if errors.Is(err, redis.Nil) {
		return "", ErrInvalidCode
	}
	if err != nil {
		return "", fmt.Errorf("get code: %w", err)
	}

	if subtle.ConstantTimeCompare([]byte(stored), []byte(HashOTP(code, s.secret))) != 1 {
		return "", ErrInvalidCode
	}

	deleted, err := s.rdb.Del(ctx, codeKey(email)).Result()
	if err != nil {
		return "", fmt.Errorf("delete code: %w", err)
	}
	if deleted != 1 {
		return "", ErrInvalidCode
	}
	return email, nil
}
