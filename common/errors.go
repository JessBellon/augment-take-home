package common

type ErrorType struct {
	t string
}

var (
	ErrorTypeUnknown        = ErrorType{"unknown"}
	ErrorTypeIncorrectInput = ErrorType{"incorrect-input"}
)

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

func NewSlugError(msg string, slug string) SlugError {
	return SlugError{
		error:     msg,
		slug:      slug,
		errorType: ErrorTypeUnknown,
	}
}

func NewIncorrectInputError(msg string, slug string) SlugError {
	return SlugError{
		error:     msg,
		slug:      slug,
		errorType: ErrorTypeIncorrectInput,
	}
}

