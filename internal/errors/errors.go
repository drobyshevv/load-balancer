package errs

import "errors"

var (
	ErrNilPool               = errors.New("pool is nil")
	ErrNilBalancer           = errors.New("balancer is nil")
	ErrEmptyPool             = errors.New("pool is empty")
	ErrEmptyUrls             = errors.New("urls is empty")
	ErrUnknownServerID       = errors.New("unknown server id")
	ErrNilLogger             = errors.New("nil logger")
	ErrAllServersUnavailable = errors.New("all servers unavailable")
)
