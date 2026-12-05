package apperr

type Code string

const (
	BadRequest           Code = "BAD_REQUEST"
	UnsupportedMediaType Code = "UNSUPPORTED_MEDIA_TYPE"
	Validation           Code = "VALIDATION_ERROR"
	Unauthorized         Code = "UNAUTHORIZED"
	InvalidCredentials   Code = "INVALID_CREDENTIALS"
	Forbidden            Code = "FORBIDDEN"
	UserBanned           Code = "USER_BANNED"
	PurchaseRequired     Code = "PURCHASE_REQUIRED"
	NotFound             Code = "NOT_FOUND"
	Conflict             Code = "CONFLICT"
	RateLimited          Code = "RATE_LIMITED"
	Internal             Code = "INTERNAL_ERROR"
)

type Error struct {
	Code    Code
	Message string
	Fields  map[string]string
}

func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

func Invalid(field, message string) *Error {
	return &Error{Code: Validation, Message: "Validation failed", Fields: map[string]string{field: message}}
}

func (e *Error) Error() string {
	return string(e.Code) + ": " + e.Message
}
