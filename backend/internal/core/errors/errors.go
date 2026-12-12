package core_errors

import "errors"

var (
	ErrInternal       = errors.New("internal server error")
	ErrInvalidRequest = errors.New("invalid request")
	ErrInvalidJSON    = errors.New("invalid JSON request")
	ErrNotAuthorized  = errors.New("not authorized")
	ErrInvalidToken   = errors.New("invalid access token")
)
