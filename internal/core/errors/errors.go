package errs

import "errors"

var (
	ErrInvalidJWT    = errors.New("invalid JWT")
	ErrInvalidArg    = errors.New("invalid argument")
	ErrInternal      = errors.New("internal error")
	ErrAlreadyExists = errors.New("already exists")
	ErrNotFound      = errors.New("not found")
	ErrUnauth        = errors.New("unauthorized")
)
