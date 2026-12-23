package user

import "context"

// Store — Service'ga kerak bo'lgan repository metodlari.
type Store interface {
	GetByID(ctx context.Context, id int) (*User, error)
	FindOrCreateByEmail(ctx context.Context, email string) (int, error)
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

func (s *Service) FindOrCreateByEmail(ctx context.Context, email string) (int, error) {
	return s.store.FindOrCreateByEmail(ctx, email)
}
