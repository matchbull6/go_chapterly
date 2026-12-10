package genres

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/matchbull6/go_chapterly/backend-go/internal/db"
)

//go:embed genres.json
var seedJSON []byte

type seedGenre struct {
	Code     string            `json:"code"`
	Names    map[string]string `json:"names"`
	Children []seedGenre       `json:"children"`
}

type Beginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

type SeedResult struct {
	GenresCreated bool
	NamesAdded    int64
}

func Seed(ctx context.Context, conn Beginner) (SeedResult, error) {
	var tree []seedGenre
	if err := json.Unmarshal(seedJSON, &tree); err != nil {
		return SeedResult{}, fmt.Errorf("parse genres.json: %w", err)
	}

	var res SeedResult
	err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		q := db.New(tx)
		exists, err := q.GenresExist(ctx)
		if err != nil {
			return err
		}
		if !exists {
			if err := createTree(ctx, q, tree, nil); err != nil {
				return err
			}
			res.GenresCreated = true
		}
		res.NamesAdded, err = addMissingNames(ctx, q, tree)
		return err
	})
	if err != nil {
		return SeedResult{}, err
	}
	return res, nil
}

func createTree(ctx context.Context, q *db.Queries, genres []seedGenre, parentID *int32) error {
	for i, g := range genres {
		id, err := q.CreateGenre(ctx, db.CreateGenreParams{Code: g.Code, ParentID: parentID, Position: int16(i)})
		if err != nil {
			return fmt.Errorf("genre %s: %w", g.Code, err)
		}
		if err := createTree(ctx, q, g.Children, &id); err != nil {
			return err
		}
	}
	return nil
}

func addMissingNames(ctx context.Context, q *db.Queries, genres []seedGenre) (int64, error) {
	var added int64
	for _, g := range genres {
		for locale, name := range g.Names {
			n, err := q.AddMissingGenreName(ctx, db.AddMissingGenreNameParams{Code: g.Code, Locale: locale, Name: name})
			if err != nil {
				return 0, fmt.Errorf("genre %s name %s: %w", g.Code, locale, err)
			}
			added += n
		}
		n, err := addMissingNames(ctx, q, g.Children)
		if err != nil {
			return 0, err
		}
		added += n
	}
	return added, nil
}
