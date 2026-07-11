package errs

import "errors"

var (
	ErrInvalidJWT = errors.New("Invalid JWT")
)
