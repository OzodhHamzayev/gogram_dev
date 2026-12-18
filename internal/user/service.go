package user

import "context"

// Store — Service'ga kerak bo'lgan repository metodlari.
type Store interface {
	GetByID(ctx context.Context, id int) (*User, error)
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) GetByID(ctx context.Context, id int) (*User, error) {
	return s.store.GetByID(ctx, id)
}
