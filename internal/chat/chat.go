package chat

import (
	"log/slog"
	"time"
)

type Chat struct {
	ID        int64
	DirectKey *string    
	CreatedAt time.Time
	UpdatedAt *time.Time 
	slog slog.Logger
}

