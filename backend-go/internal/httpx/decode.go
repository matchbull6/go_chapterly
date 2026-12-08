package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
)

const maxBodyBytes = 1 << 20

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	if err := v.RegisterValidation("nocontrol", noControl); err != nil {
		panic(err)
	}
	return v
}

func noControl(fl validator.FieldLevel) bool {
	return !strings.ContainsFunc(fl.Field().String(), unicode.IsControl)
}

func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/json" {
		return apperr.New(apperr.UnsupportedMediaType, "Content-Type must be application/json")
	}

	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperr.New(apperr.BadRequest, "Body must contain a single JSON object")
	}

	return Validate(dst)
}

func Validate(v any) error {
	err := validate.Struct(v)
	if err == nil {
		return nil
	}

	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return err
	}

	fields := make(map[string]apperr.FieldError, len(verrs))
	for _, fe := range verrs {
		fields[fe.Field()] = fieldError(fe)
	}
	return &apperr.Error{Code: apperr.Validation, Message: "Validation failed", Fields: fields}
}

func decodeError(err error) error {
	var maxErr *http.MaxBytesError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &maxErr):
		return apperr.New(apperr.BadRequest, "Body is too large")
	case errors.As(err, &typeErr):
		return apperr.New(apperr.BadRequest, "Field "+typeErr.Field+" has wrong type")
	case errors.Is(err, io.EOF):
		return apperr.New(apperr.BadRequest, "Body is empty")
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return apperr.New(apperr.BadRequest, "Unknown field "+strings.TrimPrefix(err.Error(), "json: unknown field "))
	default:
		return apperr.New(apperr.BadRequest, "Invalid JSON")
	}
}

func fieldError(fe validator.FieldError) apperr.FieldError {
	switch fe.Tag() {
	case "required":
		return apperr.FieldRequired()
	case "email":
		return apperr.FieldInvalidEmail()
	case "oneof":
		return apperr.FieldNotAllowed(strings.Fields(fe.Param()))
	case "min", "max":
		n, err := strconv.Atoi(fe.Param())
		if err != nil {
			return apperr.FieldInvalid()
		}
		numeric := isNumber(fe.Kind())
		switch {
		case fe.Tag() == "min" && numeric:
			return apperr.FieldTooSmall(n)
		case fe.Tag() == "min":
			return apperr.FieldTooShort(n)
		case numeric:
			return apperr.FieldTooLarge(n)
		default:
			return apperr.FieldTooLong(n)
		}
	default:
		return apperr.FieldInvalid()
	}
}

func isNumber(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	default:
		return false
	}
}
