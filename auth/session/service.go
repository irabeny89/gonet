package session

import (
	"context"
	"fmt"
)

type Repository interface {
	ensureTable(ctx context.Context) error
	ensureUpdateTrigger(ctx context.Context) error
	ensureIndex(ctx context.Context) error
	Insert(uID int64, exp string) error
	byID(id int64) (*Model, error)
	ByUserID(uID int64) (*Model, error)
	ByToken(t string) (*Model, error)
	Expire(sID int64) error
}
type Service struct {
	repo Repository
}

// NewService instantiates a session service
func NewService(repo Repository) *Service {
	return &Service{repo}
}

// InitStore initializes the session table by creating table, index, trigger etc.
func (s *Service) InitStore(ctx context.Context) error {
	if err := s.repo.ensureTable(ctx); err != nil {
		return fmt.Errorf("auth/session: failed to ensure table: %w", err)
	}
	if err := s.repo.ensureUpdateTrigger(ctx); err != nil {
		return fmt.Errorf("auth/session: failed to ensure update trigger: %w", err)
	}
	if err := s.repo.ensureIndex(ctx); err != nil {
		return fmt.Errorf("auth/session: failed to ensure index: %w", err)
	}
	return nil
}

// Session uses the values in the url map, e.g the id, to get a session.
func (s *Service) Session(id int64) (*Model, error) {
	return s.repo.byID(id)
}

func (s *Service) SessionByToken(t string) (*Model, error) {
	return s.repo.ByToken(t)
}

func (s *Service) Logout(t string) error {
	ses, err := s.repo.ByToken(t)
	if err != nil {
		return fmt.Errorf("failed to get session by token: %w", err)
	}
	if err := s.repo.Expire(ses.ID); err != nil {
		return fmt.Errorf("failed to expire session by id: %w", err)
	}
	return nil
}
