package common

type ErrorType struct {
	t string
}

var (
	ErrorTypeUnknown        = ErrorType{"unknown"}
	ErrorTypeIncorrectInput = ErrorType{"incorrect-input"}

// 	ErrorTypeAuthorization  = ErrorType{"authorization"}

// Resource & State
// ErrNotFound = errors.New("resource not found")
// // ErrAlreadyExists = errors.New("resource already exists")
// // ErrConflict      = errors.New("state conflict") // e.g., optimistic locking, invalid state transition
// //
// // Input & Validation
// ErrInvalidArgument = errors.New("invalid argument")
// ErrPrecondition    = errors.New("precondition failed")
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
// • Transport Independence. By using ErrorType{"incorrect-input"} instead of http.StatusBadRequest, the domain package stays completely decoupled from net/http or gRPC status packages.
// • Client-Friendly Slugs. Slug() provides a stable, machine-readable error code (e.g., "training-already-booked") for frontend localization or API consumers, while Error() carries internal context for logging.
// • Safe Unwrapping. Implementing SlugErrorer as an interface allows domain entities to define their own strongly-typed error structs while letting a single HTTP middleware or handler catch all of them uniformly with errors.As.
// SlugErrorer is implemented by errors that know how they should be presented to the API client.
// Apart from SlugError, domain errors with their own types can implement it as well.
//
// It's matched with errors.As, so it keeps working for wrapped errors.
type SlugErrorer interface {
	error
	Slug() string
	ErrorType() ErrorType
}

type SlugError struct {
	error     string
	slug      string
	errorType ErrorType
}

func (s SlugError) Error() string {
	return s.error
}

func (s SlugError) Slug() string {
	return s.slug
}

func (s SlugError) ErrorType() ErrorType {
	return s.errorType
}

func NewSlugError(error string, slug string) SlugError {
	return SlugError{
		error:     error,
		slug:      slug,
		errorType: ErrorTypeUnknown,
	}
}

// func NewAuthorizationError(error string, slug string) SlugError {
// 	return SlugError{
// 		error:     error,
// 		slug:      slug,
// 		errorType: ErrorTypeAuthorization,
// 	}
// }

func NewIncorrectInputError(error string, slug string) SlugError {
	return SlugError{
		error:     error,
		slug:      slug,
		errorType: ErrorTypeIncorrectInput,
	}
}
