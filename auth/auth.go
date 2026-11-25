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
	"strconv"

	"github.com/irabeny89/gonet/email"
	"github.com/irabeny89/gonet/helper"
	"github.com/irabeny89/gonet/internal/config"
	"github.com/irabeny89/gonet/internal/session"
	"github.com/irabeny89/gonet/internal/user"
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
	Session(id int64) (*session.Model, error)
}
type UserService interface {
	AccessCode(uEmail string, shouldSend bool, emailBody user.EmailBodyFunc) (string, error)
	InitStore(ctx context.Context) error
	Login(uEmail string, code string) (sessionID int64, email string, err error)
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
	logger         Logger
	userService    UserService
	sessionService SessionService
}

// NewAuthPasswordlessSession instantiates an AuthPasswordlessSession, wiring it
// to the provided database querier, logger, email sender, and hasher. It returns
// a fully configured session service ready for use, or nil if any parameter is
// invalid.
func NewAuthPasswordlessSession(lgr Logger, usrSrv UserService, sesSrv SessionService) *AuthPasswordlessSession {
	return &AuthPasswordlessSession{
		lgr,
		usrSrv,
		sesSrv,
	}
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
// Endpoint /api/v1/auth/code
// Request body {"email:"a@b.c"}
func (a *AuthPasswordlessSession) AccessCodeHandler(shouldSend bool, emailBody user.EmailBodyFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := &AccessCodeReqBodyDTO{}
		if err := helper.DecodeJSONBody(w, r, b, config.BodySizeJSON); err != nil {
			a.logger.Error("failed to decode json request body", "service", "auth", "handler", "AccessCodeHandler", "error", err)
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		msg, err := a.userService.AccessCode(b.Email, shouldSend, emailBody)
		if err != nil {
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			if errors.Is(err, user.ErrGenOTP) {
				a.logger.Error("failed to generate otp", "service", "auth", "handler", "AccessCodeHandler", "error", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			} else if errors.Is(err, user.ErrTimeParse) {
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
				Data:    &AccessCodeResDataDTO{msg},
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
		if err := helper.DecodeJSONBody(w, r, b, config.BodySizeJSON); err != nil {
			a.logger.Error("failed to decode json request body", "service", "auth", "handler", "LoginHandler", "error", err)
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			return
		}

		sID, email, err := a.userService.Login(b.Email, b.Code)
		if err != nil {
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			if errors.Is(err, user.ErrNotFound) {
				a.logger.Error("resource not found", "service", "auth", "handler", "LoginHandler", "error", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else if errors.Is(err, user.ErrInvalidCode) {
				a.logger.Error("invalid access code", "service", "auth", "handler", "LoginHandler", "error", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else if errors.Is(err, user.ErrExpiredCode) {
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
				Data:    &LoginResDataDTO{sID, email},
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	})
}

// SessionHandler handle requests to get user session by using the id in query.
func (a *AuthPasswordlessSession) SessionHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			a.logger.Error("failed to handle session request", "service", "auth", "handler", "SessionHandler", "error", err)
			helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
		}

		s, err := a.sessionService.Session(int64(id))
		if err != nil {
			res := &ResponseDTO[any]{
				Success: false,
				Message: "something went wrong",
			}
			if errors.Is(err, sql.ErrNoRows) {
				a.logger.Error("resource not found", "service", "auth", "handler", "LoginHandler", "error", err)
				res.Message = "invalid code"
				helper.EncodeJSONResponse(a.logger, w, http.StatusBadRequest, res)
			} else {
				a.logger.Error("failed to handle session request", "service", "auth", "handler", "LoginHandler", "error", err)
				helper.EncodeJSONResponse(a.logger, w, http.StatusInternalServerError, res)
			}
		} else {
			res := &ResponseDTO[session.Model]{
				Success: true,
				Message: "success",
				Data:    s,
			}
			helper.EncodeJSONResponse(a.logger, w, http.StatusOK, res)
		}
	})
}
