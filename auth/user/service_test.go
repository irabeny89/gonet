package user

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/irabeny89/gonet/auth/session"
	"github.com/irabeny89/gonet/email"
)

const (
	testEmail     = "a@b.c"
	testCode      = "abc123"
	testHash      = "test-hash"
	testSessionID = 1
)

type TestLogger struct{}
type TestHasher struct{}
type TestEmailSender struct{}
type TestRepo struct{}
type TestSessionRepo struct{}

func (l *TestLogger) Error(msg string, args ...any) {
	fmt.Printf("msg=> %s\n", msg)
	fmt.Printf("args=> %s\n", args)
}
func (l *TestLogger) Warn(msg string, args ...any) {
	fmt.Printf("msg=> %s\n", msg)
	fmt.Printf("args=> %s\n", args)
}
func (l *TestLogger) Info(msg string, args ...any) {
	fmt.Printf("msg=> %s\n", msg)
	fmt.Printf("args=> %s\n", args)
}

func (h *TestHasher) Hash(plaintext string) string {
	return testHash
}
func (h *TestHasher) Check(plaintext, hash string) bool {
	return true
}

func (e *TestEmailSender) Send(msg email.Message) error {
	return nil
}

func (r *TestRepo) ensureTable(ctx context.Context) error {
	return nil
}
func (r *TestRepo) ensureUpdateTrigger(ctx context.Context) error {
	return nil
}
func (r *TestRepo) insert(email string, code string, role string, exp string) error {
	return nil
}
func (r *TestRepo) byEmail(e string) (*Model, error) {
	return &Model{Code: testCode, ExpiredAt: time.Now().Add(time.Second)}, nil
}
func (r *TestRepo) updateAccess(id int64, c, e string) error {
	return nil
}

func (r *TestSessionRepo) ByUserID(uID int64) (*session.Model, error) {
	return &session.Model{ID: testSessionID}, nil
}
func (r *TestSessionRepo) Expire(sID int64) error {
	return nil
}
func (r *TestSessionRepo) Insert(uID int64, token, exp string) error {
	return nil
}

func TestService_AccessCode(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		log    Logger
		email  EmailSender
		hasher Hasher
		repo   Repository
		sRepo  SessionRepository
		// Named input parameters for target function.
		uEmail     string
		shouldSend bool
		emailBody  EmailBodyFunc
		want       string
		wantErr    bool
	}{
		{
			name:       "successful access code",
			log:        &TestLogger{},
			email:      &TestEmailSender{},
			hasher:     &TestHasher{},
			repo:       &TestRepo{},
			sRepo:      &TestSessionRepo{},
			uEmail:     testEmail,
			shouldSend: false,
			emailBody: EmailBodyFunc(func(d *CodeData) (body string, isHTML bool) {
				return "", false
			}),
			want: "Access code sent to email",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.log, tt.email, tt.hasher, tt.repo, tt.sRepo)
			got, gotErr := s.AccessCode(tt.uEmail, tt.shouldSend, tt.emailBody)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("AccessCode() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("AccessCode() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if tt.want != got {
				t.Errorf("AccessCode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_Login(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		log    Logger
		email  EmailSender
		hasher Hasher
		repo   Repository
		sRepo  SessionRepository
		// Named input parameters for target function.
		uEmail  string
		code    string
		want    *LoginResData
		wantErr bool
	}{
		{
			name:   "successful login",
			log:    &TestLogger{},
			email:  &TestEmailSender{},
			hasher: &TestHasher{},
			repo:   &TestRepo{},
			sRepo:  &TestSessionRepo{},
			uEmail: testEmail,
			code:   testCode,
			want:   &LoginResData{SessionID: testSessionID},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewService(tt.log, tt.email, tt.hasher, tt.repo, tt.sRepo)
			got, gotErr := s.Login(tt.uEmail, tt.code)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("Login() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("Login() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if tt.want.SessionID != got.SessionID {
				t.Errorf("Login() = %v, want %v", got, tt.want)
			}
		})
	}
}
