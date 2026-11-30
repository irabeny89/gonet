package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/irabeny89/gonet/auth/session"
	"github.com/irabeny89/gonet/email"
	"github.com/irabeny89/gonet/helper"
	"github.com/irabeny89/gonet/internal/config"
)

type Repository interface {
	ensureTable(ctx context.Context) error
	ensureUpdateTrigger(ctx context.Context) error
	insert(email, code, role, exp string) error
	byEmail(email string) (*Model, error)
	updateAccess(id int64, c, e string) error
}
type SessionRepository interface {
	Insert(uID int64, exp string) error
	ByUserID(uID int64) (*session.Model, error)
	Expire(sID int64) error
}
type EmailSender interface {
	Send(msg email.Message) error
}
type Logger interface {
	Error(msg string, args ...any)
	Warn(msg string, args ...any)
}
type Hasher interface {
	Hash(pass string) string
	Check(pass, hash string) bool
}

type Service struct {
	logger      Logger
	emailer     EmailSender
	hash        Hasher
	repo        Repository
	sessionRepo SessionRepository
}
type CodeData struct{ Code, Expire string }

type EmailBodyFunc func(d *CodeData) (body string, isHTML bool)

type LoginResData struct {
	SessionID int64     `json:"sessionId"`
	Token     string    `json:"token"`
	Expire    time.Time `json:"expire"`
}

var (
	ErrGenOTP      = errors.New("auth/user: failed to generate otp")
	ErrTimeParse   = errors.New("auth/user: failed to parse duration time")
	ErrInvalidCode = errors.New("auth/user: invalid credentials")
	ErrExpiredCode = errors.New("auth/user: expired access code")
	ErrNotFound    = errors.New("auth/user: session not found")
)

// NewService instantiates a user service.
func NewService(log Logger, email EmailSender, hasher Hasher, repo Repository, sRepo SessionRepository) *Service {
	return &Service{log, email, hasher, repo, sRepo}
}
func (s *Service) InitStore(ctx context.Context) error {
	if err := s.repo.ensureTable(ctx); err != nil {
		return fmt.Errorf("auth/user: failed to create table: %w", err)
	}
	if err := s.repo.ensureUpdateTrigger(ctx); err != nil {
		return fmt.Errorf("auth/user: failed to create update trigger: %w", err)
	}
	return nil
}

// AccessCode uses the input to process and return an access code.
func (s *Service) AccessCode(uEmail string, shouldSend bool, emailBody EmailBodyFunc) (string, error) {
	msg := "Access code sent to email"
	sendEmail := func(d *CodeData) {
		body, isHTML := emailBody(d)
		msg := email.Message{}
		if isHTML {
			msg = email.Message{
				To:       []string{uEmail},
				Subject:  "Access OTP",
				BodyHTML: body,
			}
		} else {
			msg = email.Message{
				To:       []string{uEmail},
				Subject:  "Access OTP",
				BodyText: body,
			}
		}
		if shouldSend {
			if err := s.emailer.Send(msg); err != nil {
				s.logger.Error("failed to send access code to email", "service", "auth", "error", err)
			}
		} else {
			s.logger.Warn("%v", d)
		}
	}
	otpExp := func() (*CodeData, error) {
		c, err := helper.GenOTP(config.LenOTP, helper.Alphanumeric)
		if err != nil {
			return nil, errors.Join(ErrGenOTP, err)
		}
		eDur, err := time.ParseDuration(config.ExpOTP)
		if err != nil {
			return nil, errors.Join(ErrTimeParse, err)
		}
		e := time.Now().Add(eDur).UTC().Format(time.RFC3339)
		return &CodeData{c, e}, nil
	}
	u, err := s.repo.byEmail(uEmail)
	if err != nil {
		// create user if not existing
		if errors.Is(err, sql.ErrNoRows) {
			d, err := otpExp()
			if err != nil {
				return "", err
			}
			if err := s.repo.insert(uEmail, d.Code, "user", d.Expire); err != nil {
				return "", fmt.Errorf("auth/user: failed to insert new user: %w", err)
			}
			go func() {
				sendEmail(d)
			}()
			return msg, nil
		}
		return "", fmt.Errorf("auth/user: failed to get user by email: %w", err)
	}
	d, err := otpExp()
	if err != nil {
		return "", err
	}
	if err := s.repo.updateAccess(u.ID, d.Code, d.Expire); err != nil {
		return "", fmt.Errorf("auth/user: failed to update access code and expiry")
	}
	go func() {
		sendEmail(d)
	}()
	return msg, nil
}

// Login uses the input to process and return response data for login request.
//
// New session is created on every successful login.
func (s *Service) Login(uEmail, code string) (*LoginResData, error) {
	u, err := s.repo.byEmail(uEmail)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Code != code {
		return nil, ErrInvalidCode
	}
	if time.Now().UTC().After(u.ExpiredAt) {
		return nil, ErrExpiredCode
	}

	expDur, err := time.ParseDuration(config.ExpSession)
	if err != nil {
		return nil, err
	}
	exp := time.Now().UTC().Add(expDur).Format(time.RFC3339)
	s.sessionRepo.Insert(u.ID, exp)
	ses, err := s.sessionRepo.ByUserID(u.ID)
	if err != nil {
		return nil, err
	}
	t := s.hash.Hash(s.PlainToken(ses))
	// invalidate code since login is ok and token generated
	s.repo.updateAccess(u.ID, "", time.Now().UTC().Format(time.RFC3339))
	return &LoginResData{ses.ID, t, ses.ExpiredAt}, nil
}

func (s *Service) PlainToken(session *session.Model) string {
	p := fmt.Sprintf("%d.%d.%s", session.ID, session.UserID, session.UpdatedAt.String())
	return p
}

func (s *Service) Logout(sID int64) error {
	return s.sessionRepo.Expire(sID)
}