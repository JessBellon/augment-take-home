package augment

import "errors"

var (
	// Resource & State
	ErrNotFound      = errors.New("resource not found")
	// ErrAlreadyExists = errors.New("resource already exists")
	// ErrConflict      = errors.New("state conflict") // e.g., optimistic locking, invalid state transition
	//
	// Input & Validation
	ErrInvalidArgument = errors.New("invalid argument")
	ErrPrecondition    = errors.New("precondition failed")
	//
	// // Auth & Access
	// ErrUnauthenticated = errors.New("unauthenticated")
	// ErrPermission      = errors.New("permission denied")
	//
	// // System & Availability
	// ErrRateLimited = errors.New("rate limit exceeded")
	// ErrUnavailable = errors.New("service unavailable")
	// ErrInternal    = errors.New("internal error")
)
