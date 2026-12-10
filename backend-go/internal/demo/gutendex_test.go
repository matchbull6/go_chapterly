package demo_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/matchbull6/go_chapterly/backend-go/internal/demo"
)

func TestFetch(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, `{"next": null, "results": [
				{"title": "Third", "languages": ["en"], "authors": [{"name": "Poe, Edgar Allan"}]},
				{"title": "Fourth", "languages": ["en"], "authors": [{"name": "Poe, Edgar Allan"}]}
			]}`)
			return
		}
		assert.Equal(t, "en", r.URL.Query().Get("languages"))
		assert.Equal(t, "false", r.URL.Query().Get("copyright"))
		_, _ = fmt.Fprintf(w, `{"next": %q, "results": [
			{"title": " Pride and Prejudice ", "languages": ["en"], "media_type": "Text",
			 "summaries": ["A novel about manners.", "Second summary"],
			 "subjects": ["Love stories -- Fiction", "Sisters -- Fiction", "Love stories"],
			 "authors": [{"name": "Austen, Jane"}, {"name": "Austen, Jane"}]},
			{"title": "No authors", "languages": ["en"], "authors": []},
			{"title": "Bad language", "languages": ["grc"], "authors": [{"name": "Homer"}]},
			{"title": "Odyssey (audio)", "languages": ["en"], "media_type": "Sound",
			 "authors": [{"name": "Homer"}, {"name": "Tolstoy, Leo, graf"}]}
		]}`, server.URL+"/books/?page=2")
	}))
	defer server.Close()

	client := demo.Client{HTTP: server.Client(), BaseURL: server.URL + "/books/"}
	books, err := client.Fetch(context.Background(), "en", 3)
	require.NoError(t, err)

	assert.Equal(t, []demo.Book{
		{
			Title:       "Pride and Prejudice",
			Description: "A novel about manners.",
			Language:    "en",
			Format:      "ebook",
			Tags:        []string{"love stories", "sisters"},
			Authors:     []string{"Jane Austen"},
		},
		{
			Title:    "Odyssey (audio)",
			Language: "en",
			Format:   "audiobook",
			Tags:     []string{},
			Authors:  []string{"Homer", "Leo Tolstoy"},
		},
		{
			Title:    "Third",
			Language: "en",
			Format:   "ebook",
			Tags:     []string{},
			Authors:  []string{"Edgar Allan Poe"},
		},
	}, books)
}

func TestFetchRetries(t *testing.T) {
	tests := []struct {
		name     string
		statuses []int
		calls    int
		err      string
	}{
		{name: "server error then success", statuses: []int{503, 200}, calls: 2},
		{name: "gives up after all attempts", statuses: []int{503, 502, 500}, calls: 3, err: "status 500"},
		{name: "client error is not retried", statuses: []int{404}, calls: 1, err: "status 404"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				status := tt.statuses[calls]
				calls++
				w.WriteHeader(status)
				if status == http.StatusOK {
					_, _ = fmt.Fprint(w, `{"next": null, "results": [
						{"title": "Emma", "languages": ["en"], "authors": [{"name": "Austen, Jane"}]}
					]}`)
				}
			}))
			defer server.Close()

			client := demo.Client{HTTP: server.Client(), BaseURL: server.URL + "/books/", Attempts: 3, Backoff: time.Millisecond}
			books, err := client.Fetch(context.Background(), "en", 10)
			assert.Equal(t, tt.calls, calls)
			if tt.err != "" {
				require.ErrorContains(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			require.Len(t, books, 1)
		})
	}
}

func TestFetchStaysOnBaseHost(t *testing.T) {
	foreignCalls := 0
	foreign := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		foreignCalls++
		_, _ = fmt.Fprint(w, `{"next": null, "results": []}`)
	}))
	defer foreign.Close()

	tests := []struct {
		name    string
		handler http.HandlerFunc
		err     string
	}{
		{
			name: "next page on another host",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				_, _ = fmt.Fprintf(w, `{"next": %q, "results": []}`, foreign.URL+"/books/?page=2")
			},
			err: "next page outside",
		},
		{
			name: "redirect to another host",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, foreign.URL+"/books/", http.StatusFound)
			},
			err: "redirect to foreign host",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			foreignCalls = 0
			server := httptest.NewServer(tt.handler)
			defer server.Close()

			client := demo.Client{HTTP: server.Client(), BaseURL: server.URL + "/books/"}
			_, err := client.Fetch(context.Background(), "en", 10)
			require.ErrorContains(t, err, tt.err)
			assert.Zero(t, foreignCalls)
		})
	}
}
