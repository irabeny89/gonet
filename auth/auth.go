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

	"github.com/irabeny89/gonet/email"
	"github.com/irabeny89/gonet/helper"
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
type LoginResDataDTO struct {
	SessionID int64  `json:"sessionId"`
	Email     string `json:"email"`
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
	db          DBQuerier
	logger      Logger
	emailClient EmailSender
	hasher      Hasher
}

const (
	otpLen              = 8
	otpExpStr           = "15m"
	jsonBodySize  int64 = 1048576
	timeFmt             = "strftime('%Y-%m-%dT%H:%M:%SZ', 'now')"
	sessionExpStr       = "720h" // 30 days = 720h
	sessionTable        = "sessions"
	userTable           = "gonet_auth"
)

// NewAuthPasswordlessSession instantiates an AuthPasswordlessSession, wiring it
// to the provided database querier, logger, email sender, and hasher. It returns
// a fully configured session service ready for use, or nil if any parameter is
// invalid.
func NewAuthPasswordlessSession(db DBQuerier, logger Logger, email EmailSender, hash Hasher) *AuthPasswordlessSession {
	return &AuthPasswordlessSession{
		db,
		logger,
		email,
		hash,
	}
}

// InitStore initializes the store by instantiating the session service and user
// service with the shared database, returning an error if either service fails to
// initialize.
func (a *AuthPasswordlessSession) InitStore(ctx context.Context) error {
	s := newSessionService(a.db)
	sr := newSessionRepo(a.db)
	ur := newUserRepo(a.db)
	u := newUserService(a.db, a.logger, a.emailClient, ur, sr)
	if err := s.initStore(ctx); err != nil {
		return err
	}
	if err := u.initStore(ctx); err != nil {
		return err
	}
	return nil
}

// AccessCodeHandler processes a passwordless access code request by decoding the incoming JSON body and delegating the core logic to the user service. It decodes
// the request payload, invokes the service to generate or retrieve the access
// code, and returns the result as a JSON response, handling errors such as OTP
// generation and expiry time parsing failures.
//
// Note: set shouldSend to false in development so as not to send an actual email.
//
// Request body {"email:"a@b.c"}
func (a *AuthPasswordlessSession) AccessCodeHandler(shouldSend bool, emailBody EmailBodyFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := &AccessCodeReqBodyDTO{}
		if err := helper.DecodeJSONBody(w, r, b, jsonBodySize); err != nil {
			a.logger.Error("failed to decode json request body", "service", "auth", "handler", "AccessCodeHandler", "error", err)
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		ur := newUserRepo(a.db)
		sr := newSessionRepo(a.db)
		us := newUserService(a.db, a.logger, a.emailClient, ur, sr)
		d, err := us.accessCode(b, shouldSend, emailBody)
		if err != nil {
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			if errors.Is(err, ErrGenOTP) {
				a.logger.Error("failed to generate otp", "service", "auth", "handler", "AccessCodeHandler", "error", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			} else if errors.Is(err, ErrTimeParse) {
				a.logger.Error("failed to parse otp expiry time", "service", "auth", "handler", "AccessCodeHandler", "error", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			} else {
				a.logger.Error("failed to handle access code request", "service", "auth", "handler", "AccessCodeHandler", "error", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			}
		} else {
			res := &ResponseDTO[AccessCodeResDataDTO]{
				Success: true,
				Message: "success",
				Data:    d,
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	})
}

// LoginHandler processes a passwordless login request by decoding the JSON body, invoking the user
// service to validate the access code, and returning the appropriate success or error response with
// the corresponding HTTP status code.
//
// Request body {"email":"a@b.c","code":"GN7BX8J0"}
func (a *AuthPasswordlessSession) LoginHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := &LoginReqBodyDTO{}
		if err := helper.DecodeJSONBody(w, r, b, jsonBodySize); err != nil {
			a.logger.Error("failed to decode json request body", "service", "auth", "handler", "LoginHandler", "error", err)
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		ur := newUserRepo(a.db)
		sr := newSessionRepo(a.db)
		us := newUserService(a.db, a.logger, a.emailClient, ur, sr)
		d, err := us.login(b)
		if err != nil {
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			if errors.Is(err, ErrNotFound) {
				a.logger.Error("resource not found", "service", "auth", "handler", "LoginHandler", "error", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else if errors.Is(err, ErrInvalidCode) {
				a.logger.Error("invalid access code", "service", "auth", "handler", "LoginHandler", "error", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else if errors.Is(err, ErrExpiredCode) {
				a.logger.Error("expired access code", "service", "auth", "handler", "LoginHandler", "error", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else {
				a.logger.Error("failed to handle login request", "service", "auth", "handler", "LoginHandler", "error", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			}
		} else {
			res := &ResponseDTO[LoginResDataDTO]{
				Success: true,
				Message: "success",
				Data:    d,
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	})
}
