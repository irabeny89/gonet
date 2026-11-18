package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/irabeny89/gonet/email"
	"github.com/irabeny89/gonet/helper"
)

type userDBQuerier interface {
	// Exec executes a query without returning any rows.
	// The args are for any placeholder parameters in the query.
	//
	// Exec uses [context.Background] internally; to specify the context, use
	// [DB.ExecContext].
	Exec(query string, args ...any) (sql.Result, error)
	// ExecContext executes a query without returning any rows.
	// The args are for any placeholder parameters in the query.
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	// QueryRow executes a prepared query statement with the given arguments.
	// If an error occurs during the execution of the statement, that error will
	// be returned by a call to Scan on the returned [*Row], which is always non-nil.
	// If the query selects no rows, the [*Row.Scan] will return [ErrNoRows].
	// Otherwise, the [*Row.Scan] scans the first selected row and discards
	// the rest.
	//
	// Example usage:
	//
	//	var name string
	//	err := nameByUseridStmt.QueryRow(id).Scan(&name)
	//
	// QueryRow uses [context.Background] internally; to specify the context, use
	// [Stmt.QueryRowContext].
	QueryRow(query string, args ...any) *sql.Row
}
type userEmailSender interface {
	Send(msg email.Message) error
}
type userRepoI interface {
	ensureTable(ctx context.Context) error
	ensureUpdateTrigger(ctx context.Context) error
	insert(email, code, role, exp string) error
	byEmail(email string) (*user, error)
	updateAccess(id int64, c, e string) error
}
type sessionRepoI interface {
	ensureTable(ctx context.Context) error
	ensureUpdateTrigger(ctx context.Context) error
	ensureIndex(ctx context.Context) error
	insert(uID int64, exp string) error
	byID(id int64) (*session, error)
	byUserID(uID int64) (*session, error)
}

type user struct {
	ID        int64
	Email     string
	Code      string
	Role      string
	ExpiredAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
type userRepo struct{ db userDBQuerier }
type userService struct {
	db          userDBQuerier
	logger      userLogger
	emailer     userEmailSender
	repo        userRepoI
	sessionRepo sessionRepoI
}
type userLogger interface {
	Error(msg string, args ...any)
	Warn(msg string, args ...any)
}

type CodeData struct{ Code, Expire string }

type EmailBodyFunc func(d *CodeData) (body string, isHTML bool)

// NOTE: Errors

var (
	ErrGenOTP      = errors.New("auth/user: failed to generate otp")
	ErrTimeParse   = errors.New("auth/user: failed to parse duration time")
	ErrInvalidCode = errors.New("auth/user: invalid credentials")
	ErrExpiredCode = errors.New("auth/user: expired access code")
	ErrNotFound = errors.New("auth/user: session not found")
)

// NOTE: Repository ===

func newUserRepo(db userDBQuerier) *userRepo {
	return &userRepo{db}
}
func (ur *userRepo) ensureTable(ctx context.Context) error {
	q := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %[1]s (
		  id INTEGER PRIMARY KEY AUTOINCREMENT,
     	  email TEXT NOT NULL UNIQUE,
          code TEXT NOT NULL,
          role TEXT NOT NULL DEFAULT 'user',
          expired_at TEXT NOT NULL,
          created_at TEXT NOT NULL DEFAULT (%[2]s),
          updated_at TEXT NOT NULL DEFAULT (%[2]s)
        )
        `, userTable, timeFmt)
	if _, err := ur.db.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
func (ur *userRepo) ensureUpdateTrigger(ctx context.Context) error {
	q := fmt.Sprintf(`
	CREATE TRIGGER IF NOT EXISTS trg_%[1]s_updated
	AFTER UPDATE ON %[1]s
	BEGIN
      UPDATE %[1]s
      SET updated_at = %[2]s
      WHERE id = NEW.id;
	END;
	`, userTable, timeFmt)
	if _, err := ur.db.ExecContext(ctx, q); err != nil {
		return err
	}
	return nil
}
func (ur *userRepo) insert(email, code, role, exp string) error {
	q := fmt.Sprintf(`
		INSERT INTO %s (
		  email, code, role, expired_at
		) VALUES (?, ?, ?, ?)
	`, userTable)
	if _, err := ur.db.Exec(q, email, code, role, exp); err != nil {
		return err
	}
	return nil
}
func (ur *userRepo) byEmail(email string) (*user, error) {
	q := fmt.Sprintf(`
	SELECT id, email, code, role, expired_at, created_at, updated_at
	FROM %s
	WHERE email = ?
	`, userTable)
	u := &user{}
	var (
		expiredAt = ""
		createdAt = ""
		updatedAt = ""
	)
	row := ur.db.QueryRow(q, email)
	if err := row.Scan(&u.ID, &u.Email, &u.Code, &u.Role, &expiredAt, &createdAt, &updatedAt); err != nil {
		return nil, err
	}
	var tErr error
	if u.ExpiredAt, tErr = time.Parse(time.RFC3339, expiredAt); tErr != nil {
		return nil, tErr
	}
	if u.CreatedAt, tErr = time.Parse(time.RFC3339, createdAt); tErr != nil {
		return nil, tErr
	}
	if u.UpdatedAt, tErr = time.Parse(time.RFC3339, updatedAt); tErr != nil {
		return nil, tErr
	}
	return u, nil
}
func (ur *userRepo) updateAccess(id int64, c, e string) error {
	q := fmt.Sprintf(`
		UPDATE
			%s
		SET
			code = ?,
			expired_at = ?
		WHERE
			id = ?
	`, userTable)
	if _, err := ur.db.Exec(q, c, e, id); err != nil {
		return err
	}
	return nil
}

// NOTE: Service ===

func newUserService(db userDBQuerier, logger userLogger, emailer userEmailSender, repo userRepoI, sessionRepo sessionRepoI) *userService {
	return &userService{db, logger, emailer, repo, sessionRepo}
}
func (s *userService) initStore(ctx context.Context) error {
	if err := s.repo.ensureTable(ctx); err != nil {
		return fmt.Errorf("auth/user: failed to create table: %w", err)
	}
	if err := s.repo.ensureUpdateTrigger(ctx); err != nil {
		return fmt.Errorf("auth/user: failed to create update trigger: %w", err)
	}
	return nil
}
func (s *userService) accessCode(b *AccessCodeReqBodyDTO, shouldSend bool, emailBody EmailBodyFunc) (*AccessCodeResDataDTO, error) {
	msg := "Access code sent to email"
	sendEmail := func(d *CodeData) {
		body, isHTML := emailBody(d)
		msg := email.Message{}
		if isHTML {
			msg = email.Message{
				To:       []string{b.Email},
				Subject:  "Access OTP",
				BodyHTML: body,
			}
		} else {
			msg = email.Message{
				To:       []string{b.Email},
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
		c, err := helper.GenOTP(otpLen, helper.Alphanumeric)
		if err != nil {
			return nil, errors.Join(ErrGenOTP, err)
		}
		eDur, err := time.ParseDuration(otpExpStr)
		if err != nil {
			return nil, errors.Join(ErrTimeParse, err)
		}
		e := time.Now().Add(eDur).UTC().Format(time.RFC3339)
		return &CodeData{c, e}, nil
	}
	u, err := s.repo.byEmail(b.Email)
	if err != nil {
		// create user if not existing
		if errors.Is(err, sql.ErrNoRows) {
			d, err := otpExp()
			if err != nil {
				return nil, err
			}
			if err := s.repo.insert(b.Email, d.Code, "user", d.Expire); err != nil {
				return nil, fmt.Errorf("auth/user: failed to insert new user: %w", err)
			}
			go func() {
				sendEmail(d)
			}()
			return &AccessCodeResDataDTO{msg}, nil
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	d, err := otpExp()
	if err != nil {
		return nil, err
	}
	if err := s.repo.updateAccess(u.ID, d.Code, d.Expire); err != nil {
		return nil, fmt.Errorf("failed to update access code and expiry")
	}
	go func() {
		// fmt.Printf("%v", o)
		sendEmail(d)
	}()
	return &AccessCodeResDataDTO{msg}, nil
}
func (s *userService) login(b *LoginReqBodyDTO) (*LoginResDataDTO, error) {
	u, err := s.repo.byEmail(b.Email)
	if err != nil && errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} 
	if err != nil {
		return nil, err
	}
	if u.Code != b.Code {
		return nil, ErrInvalidCode
	}
	if time.Now().UTC().After(u.ExpiredAt) {
		return nil, ErrExpiredCode
	}

	expDur, err := time.ParseDuration(sessionExpStr)
	if err != nil {
		return nil, err
	}
	exp := time.Now().UTC().Add(expDur).Format(time.RFC3339)
	s.sessionRepo.insert(u.ID, exp)
	session, err := s.sessionRepo.byUserID(u.ID)
	if err != nil {
		return nil, err
	}
	return &LoginResDataDTO{session.ID, u.Email}, nil
}
