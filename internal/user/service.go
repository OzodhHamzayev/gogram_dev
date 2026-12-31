package user

import "context"

// Store — Service'ga kerak bo'lgan repository metodlari.
type Store interface {
	GetByID(ctx context.Context, id int) (*User, error)
	FindOrCreateByEmail(ctx context.Context, email string) (int, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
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

func (s *Service) GetByUsername(ctx context.Context, username string) (*User, error) {
	return s.store.GetUserByUsername(ctx, username)
}
