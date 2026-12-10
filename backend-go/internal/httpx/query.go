package httpx

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
)

const (
	DefaultLocale = "en"
	defaultLimit  = 20
	maxLimit      = 100
	maxPage       = 1_000_000
)

var Locales = []string{"ru", "en"}

type Page struct {
	Page  int
	Limit int
}

func (p Page) Offset() int64 {
	return int64(p.Page-1) * int64(p.Limit)
}

type Pagination struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
	Pages int64 `json:"pages"`
}

func (p Page) Pagination(total int64) Pagination {
	limit := int64(p.Limit)
	return Pagination{Page: p.Page, Limit: p.Limit, Total: total, Pages: (total + limit - 1) / limit}
}

func ParsePage(r *http.Request) (Page, error) {
	page, err := intParam(r, "page", 1, 1, maxPage)
	if err != nil {
		return Page{}, err
	}
	limit, err := intParam(r, "limit", defaultLimit, 1, maxLimit)
	if err != nil {
		return Page{}, err
	}
	return Page{Page: page, Limit: limit}, nil
}

func ParseLocale(r *http.Request) (string, error) {
	return EnumParam(r, "locale", DefaultLocale, Locales)
}

func EnumParam(r *http.Request, name, fallback string, allowed []string) (string, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return fallback, nil
	}
	if !slices.Contains(allowed, v) {
		return "", apperr.Invalid(name, apperr.FieldNotAllowed(allowed))
	}
	return v, nil
}

func intParam(r *http.Request, name string, fallback, minValue, maxValue int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return fallback, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, apperr.Invalid(name, apperr.FieldInvalid())
	}
	if v < minValue {
		return 0, apperr.Invalid(name, apperr.FieldTooSmall(minValue))
	}
	if v > maxValue {
		return 0, apperr.Invalid(name, apperr.FieldTooLarge(maxValue))
	}
	return v, nil
}
