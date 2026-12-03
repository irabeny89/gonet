package session

import (
	"context"
)

type Repository interface {
	ensureTable(ctx context.Context) error
	ensureUpdateTrigger(ctx context.Context) error
	ensureIndex(ctx context.Context) error
	Insert(uID int64, token, exp string) error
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
		return err
	}
	if err := s.repo.ensureUpdateTrigger(ctx); err != nil {
		return err
	}
	if err := s.repo.ensureIndex(ctx); err != nil {
		return err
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
		return err
	}
	if err := s.repo.Expire(ses.ID); err != nil {
		return err
	}
	return nil
}
