package genres_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/apitest"
	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/httpx"
	"github.com/matchbull6/go_chapterly/backend-go/internal/testdb"
)

type genre struct {
	ID       int32  `json:"id"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	ParentID *int32 `json:"parent_id"`
	Position int32  `json:"position"`
}

func TestList(t *testing.T) {
	ctx := context.Background()
	tx := testdb.Tx(t)
	_, err := genres.Seed(ctx, tx)
	require.NoError(t, err)

	_, err = tx.Exec(ctx, `
		DELETE FROM genre_names WHERE locale = 'ru'
		  AND genre_id = (SELECT id FROM genres WHERE code = 'wuxia')`)
	require.NoError(t, err)
	_, err = tx.Exec(ctx, `
		DELETE FROM genre_names
		WHERE genre_id = (SELECT id FROM genres WHERE code = 'litrpg')`)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.Handle("GET /genres", httpx.Handle(http.StatusOK, genres.NewHandler(db.New(tx)).List))

	get := func(query string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/genres"+query, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		apitest.Check(t, req, rec)
		return rec
	}
	list := func(query string) map[string]genre {
		rec := get(query)
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var items []genre
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &items))
		require.Len(t, items, 73)
		require.Equal(t, "action", items[0].Code)
		require.Nil(t, items[22].ParentID)
		require.NotNil(t, items[23].ParentID)
		byCode := make(map[string]genre, len(items))
		for _, g := range items {
			byCode[g.Code] = g
		}
		return byCode
	}

	en := list("")
	assert.Equal(t, "Dark fantasy", en["dark_fantasy"].Name)
	assert.Equal(t, en["fantasy"].ID, *en["dark_fantasy"].ParentID)
	assert.Equal(t, int32(10), en["dark_fantasy"].Position)

	ru := list("?locale=ru")
	assert.Equal(t, "Тёмное фэнтези", ru["dark_fantasy"].Name)
	assert.Equal(t, "Wuxia", ru["wuxia"].Name)
	assert.Equal(t, "litrpg", ru["litrpg"].Name)

	rec := get("?locale=de")
	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
	assert.JSONEq(t, `{
		"code": "VALIDATION_ERROR",
		"message": "Validation failed",
		"fields": {"locale": {"code": "not_allowed", "params": {"allowed": ["ru", "en"]}}}
	}`, rec.Body.String())
}
