package genres

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

var locales = []string{"ru", "en"}

const defaultLocale = "en"

type Response struct {
	ID       int32  `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	ParentID *int32 `json:"parent_id"`
	Position int16  `json:"position"`
}

type Handler struct {
	q *db.Queries
}

func NewHandler(q *db.Queries) *Handler {
	return &Handler{q: q}
}

func (h *Handler) List(r *http.Request, _ httpx.Empty) ([]Response, error) {
	locale := r.URL.Query().Get("locale")
	if locale == "" {
		locale = defaultLocale
	}
	if !slices.Contains(locales, locale) {
		return nil, apperr.Invalid("locale", apperr.FieldNotAllowed(locales))
	}

	rows, err := h.q.ListGenres(r.Context(), locale)
	if err != nil {
		return nil, fmt.Errorf("list genres: %w", err)
	}

	resp := make([]Response, len(rows))
	for i, g := range rows {
		resp[i] = Response{ID: g.ID, Code: g.Code, Name: g.Name, ParentID: g.ParentID, Position: g.Position}
	}
	return resp, nil
}
