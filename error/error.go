package errs

import (
	"errors"
)

var (
	ErrNotJSON       = errors.New("Content-Type must be application/json")
	ErrBodyTooLarge  = errors.New("Request body too large")
	ErrShortPassword = errors.New("password cannot be less than 8 letters")
	ErrEmailExist    = errors.New("email already exist")
	ErrInvalidLogin = errors.New("email or password incorrect")
	ErrInvalidToken = errors.New("token invalid or expired")
	ErrTokenExpired = errors.New("token expired")
)
