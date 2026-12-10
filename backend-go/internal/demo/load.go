package demo

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
)

var (
	ErrBooksExist = errors.New("books already exist, demo seed runs only on an empty catalog")
	ErrNoGenres   = errors.New("no genres, run `seed genres` first")
)

var (
	forms        = []string{"novel", "novel", "novel", "novella", "story", "story_collection", "poetry_collection"}
	notSlugChars = regexp.MustCompile(`[^a-z0-9]+`)
)

const EmailDomain = "@demo.invalid"

const (
	maxGenres     = 3
	publishWindow = 365 * 24 * time.Hour
)

type Beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type Result struct {
	Authors int
	Books   int
}

func Load(ctx context.Context, conn Beginner, books []Book, rnd *rand.Rand, now time.Time) (Result, error) {
	var res Result
	err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		exists, err := q.BooksExist(ctx)
		if err != nil {
			return err
		}
		if exists {
			return ErrBooksExist
		}

		genres, err := q.ListGenres(ctx, "en")
		if err != nil {
			return err
		}
		if len(genres) == 0 {
			return ErrNoGenres
		}
		genreIDs := make([]int32, len(genres))
		for i, g := range genres {
			genreIDs[i] = g.ID
		}

		l := loader{q: q, rnd: rnd, now: now, genreIDs: genreIDs, users: map[string]uuid.UUID{}, usernames: map[string]bool{}}
		for _, b := range books {
			if err := l.book(ctx, b); err != nil {
				return fmt.Errorf("book %q: %w", b.Title, err)
			}
		}
		res = Result{Authors: len(l.users), Books: len(books)}
		return nil
	})
	return res, err
}

type loader struct {
	q         *db.Queries
	rnd       *rand.Rand
	now       time.Time
	genreIDs  []int32
	users     map[string]uuid.UUID
	usernames map[string]bool
}

func (l *loader) book(ctx context.Context, b Book) error {
	id, err := l.q.CreateBook(ctx, db.CreateBookParams{
		Title:       b.Title,
		Description: b.Description,
		Tags:        b.Tags,
		Language:    b.Language,
		Format:      b.Format,
		Form:        forms[l.rnd.IntN(len(forms))],
		Status:      "completed",
	})
	if err != nil {
		return err
	}

	for i, name := range b.Authors {
		userID, err := l.user(ctx, name)
		if err != nil {
			return err
		}
		err = l.q.AddBookAuthor(ctx, db.AddBookAuthorParams{BookID: id, UserID: userID, Position: int16(i), IsOwner: i == 0})
		if err != nil {
			return err
		}
	}

	for _, i := range l.rnd.Perm(len(l.genreIDs))[:1+l.rnd.IntN(maxGenres)] {
		if err := l.q.AddBookGenre(ctx, db.AddBookGenreParams{BookID: id, GenreID: l.genreIDs[i]}); err != nil {
			return err
		}
	}

	publishedAt := l.now.Add(-time.Duration(l.rnd.Int64N(int64(publishWindow))))
	_, err = l.q.PublishBook(ctx, db.PublishBookParams{ID: id, Now: publishedAt})
	return err
}

func (l *loader) user(ctx context.Context, name string) (uuid.UUID, error) {
	if id, ok := l.users[name]; ok {
		return id, nil
	}
	username := l.username(name)
	id, err := l.q.UpsertDemoUser(ctx, db.UpsertDemoUserParams{
		Username:    username,
		DisplayName: name,
		Email:       username + EmailDomain,
	})
	if err != nil {
		return uuid.Nil, err
	}
	l.users[name] = id
	return id, nil
}

func (l *loader) username(name string) string {
	base := strings.Trim(notSlugChars.ReplaceAllString(strings.ToLower(name), "_"), "_")
	if base == "" {
		base = "author"
	}
	username := base
	for n := 2; l.usernames[username]; n++ {
		username = fmt.Sprintf("%s_%d", base, n)
	}
	l.usernames[username] = true
	return username
}
