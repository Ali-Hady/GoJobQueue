package queue

import "errors"

var (
	ErrDuplicateJob   = errors.New("job already exists with the same idempotency key and endpoint")
	StaleWriteBackErr = errors.New("stale write back attempt")
)
