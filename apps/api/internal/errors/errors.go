package errors

import (
	"errors"
	"net/http"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrEmailAlreadyExists  = errors.New("email already registered")
	ErrUnauthorized        = errors.New("unauthorized access")
	ErrProjectNotFound     = errors.New("project not found")
	ErrInternalServerError = errors.New("internal server error")
    ErrInvalidToken        = errors.New("invalid or expired token")
)

func MapToStatus(err error) int {
	switch err {
	case ErrUserNotFound, ErrProjectNotFound:
		return http.StatusNotFound
	case ErrInvalidCredentials, ErrUnauthorized, ErrInvalidToken:
		return http.StatusUnauthorized
	case ErrEmailAlreadyExists:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
