package chat

import "time"

type Chat struct {
	ID        int64
	DirectKey *string    
	CreatedAt time.Time
	UpdatedAt *time.Time 
}
