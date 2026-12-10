package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/joho/godotenv"

	"github.com/matchbull6/go_chapterly/backend-go/internal/genres"
	"github.com/matchbull6/go_chapterly/backend-go/internal/postgres"
)

const usage = "usage: seed genres"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) != 1 || args[0] != "genres" {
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
