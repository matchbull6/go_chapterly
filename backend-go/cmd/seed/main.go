package main

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/matchbull6/go_chapterly/backend-go/internal/demo"
	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/postgres"
)

const usage = "usage: seed genres|demo"

var demoLanguages = []struct {
	code  string
	limit int
}{
	{"en", 100},
	{"ru", 20},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 || (args[0] != "genres" && args[0] != "demo") {
		return errors.New(usage)
	}

	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}

	ctx := context.Background()
	pool, err := postgres.Open(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()

	if args[0] == "demo" {
		return seedDemo(ctx, pool)
	}
	return seedGenres(ctx, pool)
}

func seedGenres(ctx context.Context, pool *pgxpool.Pool) error {
	res, err := genres.Seed(ctx, pool)
	if err != nil {
		return err
	}
	if res.GenresCreated {
		fmt.Println("genres created")
	} else {
		fmt.Println("genres already exist, tree skipped")
	}
	fmt.Printf("names added: %d\n", res.NamesAdded)
	return nil
}

func seedDemo(ctx context.Context, pool *pgxpool.Pool) error {
	if os.Getenv("APP_ENV") == "prod" {
		return errors.New("demo seed is for development only")
	}

	client := demo.Client{HTTP: &http.Client{Timeout: 2 * time.Minute}, BaseURL: demo.GutendexURL, Attempts: 3, Backoff: 5 * time.Second}
	var books []demo.Book
	for _, lang := range demoLanguages {
		fmt.Printf("fetching %s books from gutendex...\n", lang.code)
		fetched, err := client.Fetch(ctx, lang.code, lang.limit)
		if err != nil {
			return err
		}
		books = append(books, fetched...)
	}

	rnd := rand.New(rand.NewPCG(1, 2))
	res, err := demo.Load(ctx, pool, books, rnd, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("books: %d, authors: %d\n", res.Books, res.Authors)
	return nil
}
