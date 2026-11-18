package auth

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/irabeny89/gonet/email"
)

const testCode = "12345678"

type TestDB struct{}
type TestLogger struct{}
type TestEmailer struct{}
type TestRepo struct{}
type TestSessionRepo struct{}

type SQLResult struct{}

func (sr *SQLResult) LastInsertId() (int64, error) {
	return 1, nil
}
func (sr *SQLResult) RowsAffected() (int64, error) {
	return 1, nil
}

func (d *TestDB) QueryRow(query string, args ...any) *sql.Row {
	return &sql.Row{}
}
func (d *TestDB) Exec(query string, args ...any) (sql.Result, error) {
	return &SQLResult{}, nil
}
func (d *TestDB) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return &SQLResult{}, nil
}

func (l *TestLogger) Error(msg string, args ...any) {}
func (l *TestLogger) Warn(msg string, args ...any)  {}

func (e *TestEmailer) Send(msg email.Message) error {
	return nil
}

func (r *TestRepo) ensureTable(ctx context.Context) error {
	return nil
}
func (r *TestRepo) ensureUpdateTrigger(ctx context.Context) error {
	return nil
}
func (r *TestRepo) insert(email, code, role, exp string) error {
	return nil
}
func (r *TestRepo) byEmail(email string) (*user, error) {
	exp := time.Now().Add(time.Minute).UTC()
	return &user{Code: testCode, ExpiredAt: exp}, nil
}
func (r *TestRepo) updateAccess(id int64, c, e string) error {
	return nil
}

func (sr *TestSessionRepo) ensureTable(ctx context.Context) error {
	return nil
}
func (sr *TestSessionRepo) ensureUpdateTrigger(ctx context.Context) error {
	return nil
}
func (sr *TestSessionRepo) ensureIndex(ctx context.Context) error {
	return nil
}
func (sr *TestSessionRepo) insert(uID int64, exp string) error {
	return nil
}
func (sr *TestSessionRepo) byID(id int64) (*session, error) {
	return &session{}, nil
}
func (sr *TestSessionRepo) byUserID(uID int64) (*session, error) {
	return &session{}, nil
}

func TestAccessCode(t *testing.T) {
	tests := []struct {
		name    string
		arg     *AccessCodeReqBodyDTO
		wantErr bool
	}{{
		name:    "send access code via email",
		arg:     &AccessCodeReqBodyDTO{Email: "a@b.c"},
		wantErr: false,
	}}

	eb := func(d *CodeData) (body string, isHTML bool) {
		return "code: 123456", false
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				db      = &TestDB{}
				log     = &TestLogger{}
				email   = &TestEmailer{}
				repo    = &TestRepo{}
				sesRepo = &TestSessionRepo{}
			)
			us := newUserService(db, log, email, repo, sesRepo)
			if _, err := us.accessCode(tt.arg, false, eb); err != nil && tt.wantErr {
				t.Errorf("expect no error but got: %v", err)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name    string
		arg     *LoginReqBodyDTO
		wantErr bool
	}{{
		name:    "login successfully",
		arg:     &LoginReqBodyDTO{Email: "a@b.c", Code: testCode},
		wantErr: false,
	}}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				db      = &TestDB{}
				log     = &TestLogger{}
				email   = &TestEmailer{}
				repo    = &TestRepo{}
				sesRepo = &TestSessionRepo{}
			)
			us := newUserService(db, log, email, repo, sesRepo)
			if _, err := us.login(tt.arg); err != nil {
				t.Errorf("expect no error but got: %v", err)
			}
		})
	}
}
