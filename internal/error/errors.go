package apperror

import "errors"

var (
	ErrUnauthorized   = errors.New("Unauthorized")
	ErrNoRowFound     = errors.New("No Rows Found")
	ErrInternalServer = errors.New("Internal Server Error")
	ErrNoFields       = errors.New("No Fields Found")
	ErrInvalidCred    = errors.New("Invalid Credentials")
	ErrNoRowsInserted = errors.New("No Rows Inserted")
	ErrForbidden      = errors.New("Forbidden")
)
