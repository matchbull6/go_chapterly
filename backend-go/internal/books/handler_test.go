package books_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apitest"
	"github.com/matchbull6/go_chapterly/backend-go/internal/books"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

type item struct {
	ID       string `json:"id"`
	PublicID int64  `json:"public_id"`
	Title    string `json:"title"`
	Authors  []struct {
		Username string `json:"username"`
	} `json:"authors"`
	Genres []struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"genres"`
	Format string `json:"format"`
}

type list struct {
	Items      []item           `json:"items"`
	Pagination httpx.Pagination `json:"pagination"`
}

type fixture struct {
	t   *testing.T
	ctx context.Context
	tx  pgx.Tx
	q   *db.Queries
	now time.Time
}

func (f fixture) user(username string) uuid.UUID {
	u, err := f.q.CreateUser(f.ctx, db.CreateUserParams{Username: username, DisplayName: username, Email: username + "@example.com"})
	require.NoError(f.t, err)
	return u.ID
}

func (f fixture) book(title string, authors []uuid.UUID, genreCodes []string, publishedDaysAgo int) uuid.UUID {
	id, err := f.q.CreateBook(f.ctx, db.CreateBookParams{
		Title: title, Tags: []string{}, Language: "en", Format: "ebook", Form: "novel", Status: "completed",
	})
	require.NoError(f.t, err)
	for i, a := range authors {
		require.NoError(f.t, f.q.AddBookAuthor(f.ctx, db.AddBookAuthorParams{BookID: id, UserID: a, Position: int16(i), IsOwner: i == 0}))
	}
	for _, code := range genreCodes {
		_, err := f.tx.Exec(f.ctx, `INSERT INTO book_genres (book_id, genre_id) SELECT $1, id FROM genres WHERE code = $2`, id, code)
		require.NoError(f.t, err)
	}
	if publishedDaysAgo >= 0 {
		_, err = f.q.PublishBook(f.ctx, db.PublishBookParams{ID: id, Now: f.now.AddDate(0, 0, -publishedDaysAgo)})
		require.NoError(f.t, err)
	}
	return id
}

func TestList(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	_, err := genres.Seed(ctx, tx)
	require.NoError(t, err)
	f := fixture{t: t, ctx: ctx, tx: tx, q: db.New(tx), now: time.Now()}

	jane, leo := f.user("jane"), f.user("leo")
	old := f.book("Old but updated", []uuid.UUID{leo, jane}, []string{"fantasy", "dark_fantasy"}, 30)
	f.book("Newest", []uuid.UUID{jane}, nil, 1)
	f.book("Middle", []uuid.UUID{jane}, []string{"horror"}, 10)
	f.book("Draft", []uuid.UUID{jane}, nil, -1)
	hidden := f.book("Hidden", []uuid.UUID{jane}, nil, 2)
	_, err = tx.Exec(ctx, "UPDATE books SET is_hidden = true WHERE id = $1", hidden)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, "UPDATE books SET updated_at = $2 WHERE id = $1", old, f.now)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.Handle("GET /books", httpx.Handle(http.StatusOK, books.NewHandler(db.New(tx)).List))
	get := func(query string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/books"+query, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		apitest.Check(t, req, rec)
		return rec
	}
	fetch := func(query string) list {
		rec := get(query)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var l list
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &l))
		return l
	}
	titles := func(l list) []string {
		result := []string{}
		for _, i := range l.Items {
			result = append(result, i.Title)
		}
		return result
	}

	l := fetch("")
	assert.Equal(t, []string{"Old but updated", "Newest", "Middle"}, titles(l))
	assert.Equal(t, httpx.Pagination{Page: 1, Limit: 20, Total: 3, Pages: 1}, l.Pagination)
	first := l.Items[0]
	assert.Equal(t, old.String(), first.ID)
	assert.Positive(t, first.PublicID)
	require.Len(t, first.Authors, 2)
	assert.Equal(t, "leo", first.Authors[0].Username)
	assert.Equal(t, "jane", first.Authors[1].Username)
	require.Len(t, first.Genres, 2)
	assert.Equal(t, "fantasy", first.Genres[0].Code)
	assert.Equal(t, "Dark fantasy", first.Genres[1].Name)
	assert.Empty(t, l.Items[1].Genres)

	assert.Equal(t, []string{"Newest", "Middle", "Old but updated"}, titles(fetch("?sort=published_at")))
	assert.Equal(t, "Тёмное фэнтези", fetch("?locale=ru").Items[0].Genres[1].Name)

	l = fetch("?limit=2&page=2")
	assert.Equal(t, []string{"Middle"}, titles(l))
	assert.Equal(t, httpx.Pagination{Page: 2, Limit: 2, Total: 3, Pages: 2}, l.Pagination)

	l = fetch("?page=5")
	assert.Empty(t, l.Items)
	assert.Equal(t, int64(3), l.Pagination.Total)

	for query, field := range map[string]string{
		"?page=0":       `{"page": {"code": "too_small", "params": {"min": 1}}}`,
		"?page=abc":     `{"page": {"code": "invalid"}}`,
		"?limit=101":    `{"limit": {"code": "too_large", "params": {"max": 100}}}`,
		"?sort=likes":   `{"sort": {"code": "not_allowed", "params": {"allowed": ["updated_at", "published_at"]}}}`,
		"?locale=de":    `{"locale": {"code": "not_allowed", "params": {"allowed": ["ru", "en"]}}}`,
		"?page=1000001": `{"page": {"code": "too_large", "params": {"max": 1000000}}}`,
	} {
		rec := get(query)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, query)
		assert.JSONEq(t, `{"code": "VALIDATION_ERROR", "message": "Validation failed", "fields": `+field+`}`, rec.Body.String(), query)
	}
}

func TestGet(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	_, err := genres.Seed(ctx, tx)
	require.NoError(t, err)
	f := fixture{t: t, ctx: ctx, tx: tx, q: db.New(tx), now: time.Now()}

	jane, leo := f.user("jane"), f.user("leo")
	published := f.book("Published", []uuid.UUID{leo, jane}, []string{"fantasy", "dark_fantasy"}, 3)
	_, err = tx.Exec(ctx, "UPDATE books SET description = 'About', tags = '{magic}', original_language = 'fr' WHERE id = $1", published)
	require.NoError(t, err)
	draft := f.book("Draft", []uuid.UUID{jane}, nil, -1)
	hidden := f.book("Hidden", []uuid.UUID{jane}, nil, 2)
	_, err = tx.Exec(ctx, "UPDATE books SET is_hidden = true WHERE id = $1", hidden)
	require.NoError(t, err)

	var publicID, hiddenPublicID int64
	require.NoError(t, tx.QueryRow(ctx, "SELECT public_id FROM books WHERE id = $1", published).Scan(&publicID))
	require.NoError(t, tx.QueryRow(ctx, "SELECT public_id FROM books WHERE id = $1", hidden).Scan(&hiddenPublicID))

	mux := http.NewServeMux()
	mux.Handle("GET /books/{id}", httpx.Handle(http.StatusOK, books.NewHandler(db.New(tx)).Get))
	get := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/books/"+path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		apitest.Check(t, req, rec)
		return rec
	}

	type book struct {
		item
		Description      string   `json:"description"`
		Tags             []string `json:"tags"`
		OriginalLanguage *string  `json:"original_language"`
		DownloadAccess   string   `json:"download_access"`
	}
	for _, path := range []string{strconv.FormatInt(publicID, 10), published.String()} {
		rec := get(path + "?locale=ru")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var b book
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &b))
		assert.Equal(t, published.String(), b.ID, path)
		assert.Equal(t, publicID, b.PublicID, path)
		assert.Equal(t, "Published", b.Title, path)
		assert.Equal(t, "About", b.Description, path)
		assert.Equal(t, []string{"magic"}, b.Tags, path)
		require.NotNil(t, b.OriginalLanguage, path)
		assert.Equal(t, "fr", *b.OriginalLanguage, path)
		assert.Equal(t, "all", b.DownloadAccess, path)
		require.Len(t, b.Authors, 2, path)
		assert.Equal(t, "leo", b.Authors[0].Username, path)
		require.Len(t, b.Genres, 2, path)
		assert.Equal(t, "Тёмное фэнтези", b.Genres[1].Name, path)
	}

	for _, path := range []string{
		draft.String(),
		hidden.String(),
		strconv.FormatInt(hiddenPublicID, 10),
		strconv.FormatInt(publicID+1000, 10),
		uuid.NewString(),
		"0",
		"-1",
		"abc",
		strings.ReplaceAll(published.String(), "-", ""),
	} {
		rec := get(path)
		assert.Equal(t, http.StatusNotFound, rec.Code, path)
		assert.JSONEq(t, `{"code": "NOT_FOUND", "message": "Book not found"}`, rec.Body.String(), path)
	}

	for _, path := range []string{strconv.FormatInt(publicID, 10), "abc"} {
		rec := get(path + "?locale=de")
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, path)
		assert.JSONEq(t, `{"code": "VALIDATION_ERROR", "message": "Validation failed", "fields": {"locale": {"code": "not_allowed", "params": {"allowed": ["ru", "en"]}}}}`, rec.Body.String(), path)
	}
}
