package errors

import (
	"errors"
	"net/http"
)

func FromBody(err error) error {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		return ErrBodyTooLarge
	}
	return ErrMalformedBody
}
