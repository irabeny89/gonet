// auth package contains different ways to authenticate users.
// For example, use NewAuthPasswordlessSession to create an instance for
// passwordless session authentication and call the initStore first before using
// the AccessCodeHandler and LoginHandler.
package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irabeny89/gonet/auth/session"
	"github.com/irabeny89/gonet/auth/user"
	"github.com/irabeny89/gonet/email"
	"github.com/irabeny89/gonet/helper"
	"github.com/irabeny89/gonet/internal/config"
)

type EmailSender interface {
	Send(msg email.Message) error
}
type Hasher interface {
	Hash(pass string) string
	Check(pass, hash string) bool
}
type DBQuerier interface {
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
type Logger interface {
	Error(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
}
type SessionService interface {
	InitStore(ctx context.Context) error
	SessionByToken(t string) (*session.Model, error)
	Logout(t string) error
}
type UserService interface {
	AccessCode(uEmail string, shouldSend bool, emailBody user.EmailBodyFunc) (string, error)
	InitStore(ctx context.Context) error
	Login(uEmail string, code string) (*user.LoginResData, error)
	PlainToken(session *user.Model) string
}

type AccessCodeReqBodyDTO struct {
	Email string `json:"email"`
}
type AccessCodeResDataDTO struct {
	Message string `json:"message"`
}
type LoginReqBodyDTO struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// Paging represents pagination information for API responses.
type Paging struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
	Total int `json:"total"`
}

// ResponseDTO represents the base structure for API responses.
type ResponseDTO[T any] struct {
	Success bool    `json:"success"`
	Message string  `json:"message"`
	Data    *T      `json:"data"`
	Paging  *Paging `json:"paging,omitempty"`
}

type AuthPasswordlessSession struct {
	logger         Logger
	hasher         Hasher
	userService    UserService
	sessionService SessionService
}

type CookieConfig struct {
	Domain, Path string
	Secure       bool
	SameSite     http.SameSite
}

type ClientType int

const (
	HeaderClientAPI = "api"
	HeaderClientWeb = "web"
)

const (
	ClientAPI ClientType = iota
	ClientWeb
)

const CtxKeySessionToken = "sesTkn"

var (
	ErrInvalidBearerToken = errors.New("token not in authorization header bearer token")
	ErrTokenMismatch      = errors.New("token mismatch")
	ErrSessionExpired     = errors.New("session expired")
)

// ExtractSessionToken extracts the session token from the request cookie or Authorization header,
// injecting it into the request context so downstream handlers can access it. It returns an error
// response if the token cannot be retrieved or is missing.
func ExtractSessionToken(lgr Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var (
			t   string
			res = &ResponseDTO[AccessCodeResDataDTO]{
				Success: false,
				Message: "something went wrong",
			}
		)
		c, err := r.Cookie(config.CookieSessionName)
		if err != nil {
			if errors.Is(err, http.ErrNoCookie) {
				t = strings.Replace(r.Header.Get("Authorization"), "Bearer ", "", 1)
			} else {
				lgr.Error("failed to get cookie from request", "error", err)
				helper.EncodeJSONResponse(lgr, w, http.StatusInternalServerError, res)
				return
			}
		} else {
			t = c.Value
		}
		if t == "" {
			lgr.Error("token value not found", "error", ErrInvalidBearerToken)
			res.Message = "you are not authorized"
			helper.EncodeJSONResponse(lgr, w, http.StatusUnauthorized, res)
			return
		}
		ctx := context.WithValue(r.Context(), CtxKeySessionToken, t)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// NewAuthPasswordlessSession instantiates an AuthPasswordlessSession, wiring it
// to the provided database querier, logger, email sender, and hasher. It returns
// a fully configured session service ready for use, or nil if any parameter is
// invalid.
func NewAuthPasswordlessSession(lgr Logger, hsr Hasher, usrSrv UserService, sesSrv SessionService) *AuthPasswordlessSession {
	return &AuthPasswordlessSession{
		lgr,
		hsr,
		usrSrv,
		sesSrv,
	}
}

func (a *AuthPasswordlessSession) errLog(msg, handler string, err error) {
	a.logger.Error(msg, "service", "auth", "handler", handler, "error", err)
}

// InitStore initializes the store by instantiating the session service and user
// service with the shared database, returning an error if either service fails to
// initialize.
func (a *AuthPasswordlessSession) InitStore(ctx context.Context) error {
	if err := a.sessionService.InitStore(ctx); err != nil {
		return err
	}
	if err := a.userService.InitStore(ctx); err != nil {
		return err
	}
	return nil
}

// AccessCodeHandler processes a passwordless access code POST request by decoding the incoming JSON body and delegating the core logic to the user service. It decodes
// the request payload, invokes the service to generate or retrieve the access
// code, and returns the result as a JSON response, handling errors such as OTP
// generation and expiry time parsing failures.
//
// Note: set shouldSend to false in development so as not to send an actual email.
//
// # Request body
//
// {"email:"a@b.c"}
//
// Response body
//
//	{
//	   "success": true,
//	   "message": "ok",
//	   "data": {"message": "code sent to email"}
//	}
func (a *AuthPasswordlessSession) AccessCodeHandler(shouldSend bool, emailBody user.EmailBodyFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := &ResponseDTO[AccessCodeResDataDTO]{
			Success: false,
			Message: "something went wrong",
		}
		b := &AccessCodeReqBodyDTO{}
		if err := helper.DecodeJSONBody(w, r, b, config.BodySizeJSON); err != nil {
			a.errLog("failed to decode json request body", "AccessCodeHandler", err)
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		msg, err := a.userService.AccessCode(b.Email, shouldSend, emailBody)
		if err != nil {
			if errors.Is(err, user.ErrGenOTP) {
				a.errLog("failed to generate otp", "AccessCodeHandler", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			} else if errors.Is(err, user.ErrTimeParse) {
				a.errLog("failed to parse otp expiry time", "AccessCodeHandler", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			} else {
				a.errLog("failed to handle access code request", "AccessCodeHandler", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			}
		} else {
			res.Success = true
			res.Message = "success"
			res.Data = &AccessCodeResDataDTO{msg}
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	})
}

// LoginHandler processes a passwordless login request by decoding the JSON body, invoking the user
// service to validate the access code, and returning the appropriate success or error response with
// the corresponding HTTP status code.
// 
// Note: ct and cnf are required to set auth session cookie (provided ct is ClientWeb and necessary CookieConfig is set) for browsers.
// 
// Note: cnf is not required if ct is ClientAPI because a token is returned instead for non-browser clients.
//
// Request body
//
// {"email":"a@b.c","code":"GN7BX8J0"}
//
// Response body
//
//		{
//		   "success": true,
//		   "message": "ok",
//		   "data": {
//	            "sessionId": 1,
//	            "token": "123",
//	            "expire": "2006-01-02 15:04:05.999999999 -0700 MST"
//	        }
//		}
func (a *AuthPasswordlessSession) LoginHandler(ct ClientType, cnf *CookieConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := &ResponseDTO[user.LoginResData]{
			Success: false,
			Message: "something went wrong",
		}
		b := &LoginReqBodyDTO{}
		if err := helper.DecodeJSONBody(w, r, b, config.BodySizeJSON); err != nil {
			a.errLog("failed to decode json request body", "LoginHandler", err)
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		d, err := a.userService.Login(b.Email, b.Code)
		if err != nil {
			if errors.Is(err, user.ErrUserNotFound) || errors.Is(err, user.ErrSessionNotFound) {
				a.errLog("resource not found", "LoginHandler", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else if errors.Is(err, user.ErrInvalidCode) {
				a.errLog("invalid access code", "LoginHandler", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else if errors.Is(err, user.ErrExpiredCode) {
				a.errLog("expired access code", "LoginHandler", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else {
				a.errLog("failed to handle login request", "LoginHandler", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			}
		} else {
			if ct == ClientWeb {
				http.SetCookie(w, &http.Cookie{
					Name:     config.CookieSessionName,
					Value:    d.Token,
					Path:     cnf.Path,
					Domain:   cnf.Domain,
					Secure:   cnf.Secure,
					SameSite: cnf.SameSite,
					Expires:  d.Expire,
				})
			}
			res.Success = true
			res.Message = "success"
			res.Data = d
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	})
}

// SessionHandler handle requests to get user session by using the auth token from login response in request header.
// Auth token is expected as bearer token in request header. Or as a cookie value if the prior login was done using web as client type in the handler.
//
// # Request header
//
// Authorization: Bearer token
//
// # Response body
//
//	{
//		   "success": true,
//		   "message": "ok",
//		   "data": {
//		       "id": 1,
//		       "userId": 1,
//		       ...
//		   }
//	}
func (a *AuthPasswordlessSession) SessionHandler() http.Handler {
	return ExtractSessionToken(a.logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := &ResponseDTO[session.Model]{
			Success: false,
			Message: "something went wrong",
		}

		t, err := helper.ContextValue[string](r.Context(), CtxKeySessionToken, nil)
		if err != nil {
			a.errLog("failed to extract session token from context", "SessionHandler", err)
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		s, err := a.sessionService.SessionByToken(*t)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				a.errLog("resource not found", "SessionHandler", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else {
				a.errLog("failed to handle session request", "SessionHandler", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			}
		} else {
			if s.ExpiredAt.Before(time.Now().UTC()) {
				a.errLog("session expired", "SessionHandler", ErrSessionExpired)
				res.Message = "session expired"
				helper.EncodeJSONResponse(a.logger, w, http.StatusUnauthorized, res)
			} else {
				res.Success = true
				res.Message = "success"
				res.Data = s
				helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
			}
		}
	}))
}

// LogoutHandler serves an endpoint that terminates the current session by invalidating the session
// token stored in the db, then clears the session cookie on successful logout. It
// returns a JSON response indicating whether the logout operation succeeded or failed.
//
//	{
//		   "success": true,
//		   "message": "ok"
//	}
func (a *AuthPasswordlessSession) LogoutHandler() http.Handler {
	return ExtractSessionToken(a.logger, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		res := &ResponseDTO[user.LoginResData]{
			Success: false,
			Message: "something went wrong",
		}

		t, err := helper.ContextValue[string](r.Context(), CtxKeySessionToken, nil)
		if err != nil {
			a.errLog("failed to extract session token from context", "LogoutHandler", err)
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		if err := a.sessionService.Logout(*t); err != nil {
			a.errLog("session logout failed", "LogoutHandler", err)
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
		} else {
			http.SetCookie(w, &http.Cookie{
				Name:   config.CookieSessionName,
				MaxAge: -1,
			})
			res.Success = true
			res.Message = "Logout successful"
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	}))
}
