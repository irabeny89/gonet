package auth

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/irabeny89/gonet/auth/session"
	"github.com/irabeny89/gonet/auth/user"
)

const (
	testCode      = "123abc"
	testSessionID = int64(1)
	testEmail     = "a@b.c"
	testHash      = "test-hash"
	testToken     = "test-token"
)

type TestLogger struct{}
type TestHasher struct{}
type TestUserService struct{}
type TestSessionService struct{}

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

func (u *TestUserService) InitStore(ctx context.Context) error {
	return nil
}
func (u *TestUserService) AccessCode(uEmail string, shouldSend bool, emailBody user.EmailBodyFunc) (string, error) {
	return testCode, nil
}
func (u *TestUserService) Login(uEmail string, code string) (*user.LoginResData, error) {
	return &user.LoginResData{}, nil
}
func (u *TestUserService) PlainToken(session *session.Model) string {
	return testToken
}

func (u *TestSessionService) InitStore(ctx context.Context) error {
	return nil
}
func (u *TestSessionService) SessionByToken(t string) (*session.Model, error) {
	return &session.Model{
		ExpiredAt: time.Now().Add(time.Second).UTC(),
	}, nil
}
func (u *TestSessionService) Logout(t string) error {
	return nil
}

func TestAccessCodeHandler(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{
			name:   "Successful access code request",
			body:   fmt.Sprintf(`{"email":"%s"}`, testEmail),
			status: 200,
		},
	}

	var (
		lgr    *TestLogger
		usrSrv *TestUserService
		sesSrv *TestSessionService
		hsr    *TestHasher
		ebf    user.EmailBodyFunc = user.EmailBodyFunc(func(d *user.CodeData) (string, bool) {
			return "", false
		})
		url = "/api/v1/auth/code"
	)

	a := NewAuthPasswordlessSession(lgr, hsr, usrSrv, sesSrv)
	h := a.AccessCodeHandler(false, ebf)

	for _, tt := range tests {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, url, strings.NewReader(tt.body))
		r.Header.Set("content-type", "application/json")

		h.ServeHTTP(w, r)

		if w.Code != tt.status {
			t.Errorf("AccessCodeHandler() = %d, got %d", tt.status, w.Code)
		}
	}
}

func TestLogin(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{
			name:   "Successful login",
			body:   fmt.Sprintf(`{"email": "%s","code":"%s"}`, testEmail, testCode),
			status: 200,
		},
	}

	var (
		lgr    *TestLogger
		hsr    *TestHasher
		usrSrv *TestUserService
		sesSrv *TestSessionService
		url    = "/api/v1/auth/login"
	)

	a := NewAuthPasswordlessSession(lgr, hsr, usrSrv, sesSrv)
	h := a.LoginHandler(ClientAPI, nil)

	for _, tt := range tests {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, url, strings.NewReader(tt.body))
		r.Header.Set("content-type", "application/json")

		h.ServeHTTP(w, r)

		if w.Code != tt.status {
			t.Errorf("LoginHandler() = %d, got %d", tt.status, w.Code)
		}
	}

}

func TestSessionHandler(t *testing.T) {
	tests := []struct {
		name   string
		id     int64
		status int
	}{
		{
			name:   "Successful session from id",
			id:     testSessionID,
			status: 200,
		},
	}

	var (
		lgr    *TestLogger
		hsr    *TestHasher
		usrSrv *TestUserService
		sesSrv *TestSessionService
		url    = "/api/v1/auth/sessions/1"
	)

	a := NewAuthPasswordlessSession(lgr, hsr, usrSrv, sesSrv)
	h := a.SessionHandler()

	for _, tt := range tests {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, url, nil)
		r.SetPathValue("id", "1")
		r.Header.Set("authorization", fmt.Sprintf("Bearer %s", testToken))

		h.ServeHTTP(w, r)

		if w.Code != tt.status {
			t.Errorf("SessionHandler() = %d, got %d", tt.status, w.Code)
		}
	}
}
