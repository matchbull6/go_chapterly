package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
)

type errorBody struct {
	Code    apperr.Code                  `json:"code"`
	Message string                       `json:"message"`
	Fields  map[string]apperr.FieldError `json:"fields,omitempty"`
}

var statusByCode = map[apperr.Code]int{
	apperr.BadRequest:           http.StatusBadRequest,
	apperr.UnsupportedMediaType: http.StatusUnsupportedMediaType,
	apperr.Validation:           http.StatusUnprocessableEntity,
	apperr.Unauthorized:         http.StatusUnauthorized,
	apperr.InvalidCredentials:   http.StatusUnauthorized,
	apperr.Forbidden:            http.StatusForbidden,
	apperr.UserBanned:           http.StatusForbidden,
	apperr.PurchaseRequired:     http.StatusForbidden,
	apperr.NotFound:             http.StatusNotFound,
	apperr.Conflict:             http.StatusConflict,
	apperr.RateLimited:          http.StatusTooManyRequests,
	apperr.Internal:             http.StatusInternalServerError,
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *apperr.Error
	if !errors.As(err, &appErr) {
		slog.ErrorContext(r.Context(), "internal error", "err", err, "method", r.Method, "path", r.URL.Path)
		appErr = apperr.New(apperr.Internal, "Internal server error")
	}

	status, ok := statusByCode[appErr.Code]
	if !ok {
		status = http.StatusInternalServerError
	}
	WriteJSON(w, status, errorBody{Code: appErr.Code, Message: appErr.Message, Fields: appErr.Fields})
}
