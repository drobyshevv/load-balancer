package errs

import "errors"

var (
	ErrNilPool   = errors.New("pool is nil")
	ErrEmptyPool = errors.New("pool is empty")
	ErrEmptyUrls = errors.New("urls is empty")
)
