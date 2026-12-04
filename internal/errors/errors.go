package errors

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidInput  = errors.New("invalid input")
	ErrNotFound      = errors.New("resource not found")
	ErrConflict      = errors.New("resource conflicts with an existing record")
	ErrMalformedBody = fmt.Errorf("%w: body must be a JSON object with the expected fields", ErrInvalidInput)
	ErrBodyTooLarge  = errors.New("request body is too large")
)
