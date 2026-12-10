package demo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const GutendexURL = "https://gutendex.com/books/"

const (
	maxTags      = 5
	maxRedirects = 10
)

var languageCode = regexp.MustCompile(`^[a-z]{2}$`)

type Book struct {
	Title       string
	Description string
	Language    string
	Format      string
	Tags        []string
	Authors     []string
}

type gutendexPage struct {
	Next    *string        `json:"next"`
	Results []gutendexBook `json:"results"`
}

type gutendexBook struct {
	Title     string   `json:"title"`
	Summaries []string `json:"summaries"`
	Subjects  []string `json:"subjects"`
	Languages []string `json:"languages"`
	MediaType string   `json:"media_type"`
	Authors   []struct {
		Name string `json:"name"`
	} `json:"authors"`
}

type Client struct {
	HTTP     *http.Client
	BaseURL  string
	Attempts int
	Backoff  time.Duration
}

func (c Client) Fetch(ctx context.Context, language string, limit int) ([]Book, error) {
	base, err := url.Parse(c.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}
	httpClient := *c.HTTP
	httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !sameOrigin(req.URL, base) {
			return fmt.Errorf("redirect to foreign host %s", req.URL.Host)
		}
		if len(via) >= maxRedirects {
			return fmt.Errorf("stopped after %d redirects", maxRedirects)
		}
		return nil
	}
	c.HTTP = &httpClient

	query := url.Values{"languages": {language}, "copyright": {"false"}}
	next := c.BaseURL + "?" + query.Encode()

	var books []Book
	for next != "" && len(books) < limit {
		nextURL, err := url.Parse(next)
		if err != nil || !sameOrigin(nextURL, base) {
			return nil, fmt.Errorf("next page outside %s: %s", base.Host, next)
		}
		page, err := c.fetchPage(ctx, next)
		if err != nil {
			return nil, err
		}
		for _, b := range page.Results {
			if book, ok := convert(b); ok && len(books) < limit {
				books = append(books, book)
			}
		}
		next = ""
		if page.Next != nil {
			next = *page.Next
		}
	}
	return books, nil
}

func (c Client) fetchPage(ctx context.Context, pageURL string) (gutendexPage, error) {
	var lastErr error
	for attempt := range max(c.Attempts, 1) {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return gutendexPage{}, ctx.Err()
			case <-time.After(c.Backoff * time.Duration(attempt)):
			}
		}
		page, retry, err := c.tryPage(ctx, pageURL)
		if err == nil || !retry {
			return page, err
		}
		lastErr = err
	}
	return gutendexPage{}, lastErr
}

func (c Client) tryPage(ctx context.Context, pageURL string) (gutendexPage, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return gutendexPage{}, false, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return gutendexPage{}, ctx.Err() == nil, fmt.Errorf("fetch %s: %w", pageURL, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return gutendexPage{}, resp.StatusCode >= http.StatusInternalServerError,
			fmt.Errorf("fetch %s: status %d", pageURL, resp.StatusCode)
	}

	var page gutendexPage
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return gutendexPage{}, true, fmt.Errorf("decode %s: %w", pageURL, err)
	}
	return page, false, nil
}

func convert(b gutendexBook) (Book, bool) {
	title := strings.TrimSpace(b.Title)
	if title == "" || len(b.Languages) == 0 || !languageCode.MatchString(b.Languages[0]) || len(b.Authors) == 0 {
		return Book{}, false
	}

	book := Book{Title: title, Language: b.Languages[0], Format: "ebook"}
	if b.MediaType == "Sound" {
		book.Format = "audiobook"
	}
	if len(b.Summaries) > 0 {
		book.Description = strings.TrimSpace(b.Summaries[0])
	}
	for _, a := range b.Authors {
		if name := displayName(a.Name); name != "" && !slices.Contains(book.Authors, name) {
			book.Authors = append(book.Authors, name)
		}
	}
	book.Tags = tags(b.Subjects)
	return book, len(book.Authors) > 0
}

func displayName(name string) string {
	parts := strings.Split(name, ",")
	last := strings.TrimSpace(parts[0])
	if len(parts) < 2 {
		return last
	}
	first := strings.TrimSpace(parts[1])
	if first == "" {
		return last
	}
	return first + " " + last
}

func tags(subjects []string) []string {
	result := []string{}
	for _, s := range subjects {
		tag := strings.ToLower(strings.TrimSpace(strings.Split(s, " -- ")[0]))
		if tag != "" && !slices.Contains(result, tag) {
			result = append(result, tag)
		}
		if len(result) == maxTags {
			break
		}
	}
	return result
}

func sameOrigin(u, base *url.URL) bool {
	return u.Scheme == base.Scheme && u.Host == base.Host
}
