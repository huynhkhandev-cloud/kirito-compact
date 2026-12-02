// Package apperr defines errors shared by use cases and the adapters that implement their ports.
package apperr

import "errors"

// Sentinel errors. Adapters translate driver errors into these.
var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)
