package books

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apperr"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
)

var sorts = []string{"updated_at", "published_at"}

const defaultSort = "updated_at"

type Author struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	Avatar      *string `json:"avatar"`
}

type ListItem struct {
	ID            string            `json:"id"`
	PublicID      int64             `json:"public_id"`
	Title         string            `json:"title"`
	Cover         *string           `json:"cover"`
	Authors       []Author          `json:"authors"`
	Genres        []genres.Response `json:"genres"`
	Language      string            `json:"language"`
	Format        string            `json:"format"`
	Form          string            `json:"form"`
	Status        string            `json:"status"`
	IsExclusive   bool              `json:"is_exclusive"`
	Is18Plus      bool              `json:"is_18_plus"`
	IsAIGenerated bool              `json:"is_ai_generated"`
	Price         *int32            `json:"price"`
	PublishedAt   time.Time         `json:"published_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
}

type Book struct {
	ListItem
	Description      string   `json:"description"`
	Tags             []string `json:"tags"`
	OriginalLanguage *string  `json:"original_language"`
	DownloadAccess   string   `json:"download_access"`
}

type ListResponse struct {
	Items      []ListItem       `json:"items"`
	Pagination httpx.Pagination `json:"pagination"`
}

type Handler struct {
	q *db.Queries
}

func NewHandler(q *db.Queries) *Handler {
	return &Handler{q: q}
}

func (h *Handler) List(r *http.Request, _ httpx.Empty) (ListResponse, error) {
	page, err := httpx.ParsePage(r)
	if err != nil {
		return ListResponse{}, err
	}
	sort, err := httpx.EnumParam(r, "sort", defaultSort, sorts)
	if err != nil {
		return ListResponse{}, err
	}
	locale, err := httpx.ParseLocale(r)
	if err != nil {
		return ListResponse{}, err
	}

	ctx := r.Context()
	total, err := h.q.CountCatalogBooks(ctx)
	if err != nil {
		return ListResponse{}, fmt.Errorf("count books: %w", err)
	}
	rows, err := h.q.ListCatalogBooks(ctx, db.ListCatalogBooksParams{
		Sort: sort,
		Lim:  int32(page.Limit),
		Off:  page.Offset(),
	})
	if err != nil {
		return ListResponse{}, fmt.Errorf("list books: %w", err)
	}

	ids := make([]uuid.UUID, len(rows))
	for i, b := range rows {
		ids[i] = b.ID
	}
	authors, err := h.authors(r, ids)
	if err != nil {
		return ListResponse{}, err
	}
	bookGenres, err := h.genres(r, ids, locale)
	if err != nil {
		return ListResponse{}, err
	}

	items := make([]ListItem, len(rows))
	for i, b := range rows {
		if b.PublicID == nil || b.PublishedAt == nil {
			return ListResponse{}, errors.New("published book without public id or publish date")
		}
		items[i] = ListItem{
			ID:            b.ID.String(),
			PublicID:      *b.PublicID,
			Title:         b.Title,
			Authors:       nonNil(authors[b.ID]),
			Genres:        nonNil(bookGenres[b.ID]),
			Language:      b.Language,
			Format:        b.Format,
			Form:          b.Form,
			Status:        b.Status,
			IsExclusive:   b.IsExclusive,
			Is18Plus:      b.Is18Plus,
			IsAIGenerated: b.IsAiGenerated,
			Price:         b.Price,
			PublishedAt:   b.PublishedAt.UTC(),
			UpdatedAt:     b.UpdatedAt.UTC(),
		}
	}
	return ListResponse{Items: items, Pagination: page.Pagination(total)}, nil
}

var errNotFound = apperr.New(apperr.NotFound, "Book not found")

func (h *Handler) Get(r *http.Request, _ httpx.Empty) (Book, error) {
	locale, err := httpx.ParseLocale(r)
	if err != nil {
		return Book{}, err
	}
	params, ok := bookRef(r.PathValue("id"))
	if !ok {
		return Book{}, errNotFound
	}

	b, err := h.q.GetCatalogBook(r.Context(), params)
	if errors.Is(err, pgx.ErrNoRows) {
		return Book{}, errNotFound
	}
	if err != nil {
		return Book{}, fmt.Errorf("get book: %w", err)
	}
	if b.PublicID == nil || b.PublishedAt == nil {
		return Book{}, errors.New("published book without public id or publish date")
	}

	ids := []uuid.UUID{b.ID}
	authors, err := h.authors(r, ids)
	if err != nil {
		return Book{}, err
	}
	bookGenres, err := h.genres(r, ids, locale)
	if err != nil {
		return Book{}, err
	}

	return Book{
		ID:               b.ID.String(),
		PublicID:         *b.PublicID,
		Title:            b.Title,
		Authors:          nonNil(authors[b.ID]),
		Genres:           nonNil(bookGenres[b.ID]),
		Language:         b.Language,
		Format:           b.Format,
		Form:             b.Form,
		Status:           b.Status,
		IsExclusive:      b.IsExclusive,
		Is18Plus:         b.Is18Plus,
		IsAIGenerated:    b.IsAiGenerated,
		Price:            b.Price,
		PublishedAt:      b.PublishedAt.UTC(),
		UpdatedAt:        b.UpdatedAt.UTC(),
		Description:      b.Description,
		Tags:             b.Tags,
		OriginalLanguage: b.OriginalLanguage,
		DownloadAccess:   b.DownloadAccess,
	}, nil
}

func bookRef(id string) (db.GetCatalogBookParams, bool) {
	if publicID, err := strconv.ParseInt(id, 10, 64); err == nil {
		return db.GetCatalogBookParams{PublicID: &publicID}, publicID > 0
	}
	if bookID, err := uuid.Parse(id); err == nil && len(id) == 36 {
		return db.GetCatalogBookParams{ID: &bookID}, true
	}
	return db.GetCatalogBookParams{}, false
}

func (h *Handler) authors(r *http.Request, ids []uuid.UUID) (map[uuid.UUID][]Author, error) {
	rows, err := h.q.ListBooksAuthors(r.Context(), ids)
	if err != nil {
		return nil, fmt.Errorf("list book authors: %w", err)
	}
	byBook := make(map[uuid.UUID][]Author, len(ids))
	for _, a := range rows {
		byBook[a.BookID] = append(byBook[a.BookID], Author{
			ID:          a.ID.String(),
			Username:    a.Username,
			DisplayName: a.DisplayName,
		})
	}
	return byBook, nil
}

func (h *Handler) genres(r *http.Request, ids []uuid.UUID, locale string) (map[uuid.UUID][]genres.Response, error) {
	rows, err := h.q.ListBooksGenres(r.Context(), db.ListBooksGenresParams{BookIds: ids, Locale: locale})
	if err != nil {
		return nil, fmt.Errorf("list book genres: %w", err)
	}
	byBook := make(map[uuid.UUID][]genres.Response, len(ids))
	for _, g := range rows {
		byBook[g.BookID] = append(byBook[g.BookID], genres.Response{
			ID:       g.ID,
			Code:     g.Code,
			Name:     g.Name,
			ParentID: g.ParentID,
			Position: g.Position,
		})
	}
	return byBook, nil
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
