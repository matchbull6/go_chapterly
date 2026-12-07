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

type FieldCode string

const (
	codeRequired     FieldCode = "required"
	codeInvalidEmail FieldCode = "invalid_email"
	codeTooShort     FieldCode = "too_short"
	codeTooLong      FieldCode = "too_long"
	codeTooLongBytes FieldCode = "too_long_bytes"
	codeTooSmall     FieldCode = "too_small"
	codeTooLarge     FieldCode = "too_large"
	codeNotAllowed   FieldCode = "not_allowed"
	codeInvalid      FieldCode = "invalid"
)

type FieldParams struct {
	Min     *int     `json:"min,omitempty"`
	Max     *int     `json:"max,omitempty"`
	Allowed []string `json:"allowed,omitempty"`
}

type FieldError struct {
	Code   FieldCode    `json:"code"`
	Params *FieldParams `json:"params,omitempty"`
}

type Error struct {
	Code    Code
	Message string
	Fields  map[string]FieldError
}

func New(code Code, message string) *Error {
	return &Error{Code: code, Message: message}
}

func Invalid(field string, fe FieldError) *Error {
	return &Error{Code: Validation, Message: "Validation failed", Fields: map[string]FieldError{field: fe}}
}

func FieldRequired() FieldError {
	return FieldError{Code: codeRequired}
}

func FieldInvalidEmail() FieldError {
	return FieldError{Code: codeInvalidEmail}
}

func FieldTooShort(minLen int) FieldError {
	return withMin(codeTooShort, minLen)
}

func FieldTooLong(maxLen int) FieldError {
	return withMax(codeTooLong, maxLen)
}

func FieldTooLongBytes(maxBytes int) FieldError {
	return withMax(codeTooLongBytes, maxBytes)
}

func FieldTooSmall(minValue int) FieldError {
	return withMin(codeTooSmall, minValue)
}

func FieldTooLarge(maxValue int) FieldError {
	return withMax(codeTooLarge, maxValue)
}

func FieldNotAllowed(allowed []string) FieldError {
	return FieldError{Code: codeNotAllowed, Params: &FieldParams{Allowed: allowed}}
}

func FieldInvalid() FieldError {
	return FieldError{Code: codeInvalid}
}

func withMin(code FieldCode, n int) FieldError {
	return FieldError{Code: code, Params: &FieldParams{Min: &n}}
}

func withMax(code FieldCode, n int) FieldError {
	return FieldError{Code: code, Params: &FieldParams{Max: &n}}
}

func (e *Error) Error() string {
	return string(e.Code) + ": " + e.Message
}
