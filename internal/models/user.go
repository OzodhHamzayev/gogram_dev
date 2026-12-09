package models

import (
	"time"
)

type User struct {
	ID              int64
	Email           string
	Name            string
	Bio             string
	Language        string
	Username        string
	AvatarURL       string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	EmailVerifiedAt time.Time
}
