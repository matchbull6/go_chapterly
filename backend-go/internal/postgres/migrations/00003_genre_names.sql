-- +goose Up
CREATE TABLE genre_names (
  genre_id INT  NOT NULL REFERENCES genres (id) ON DELETE CASCADE,
  locale   TEXT NOT NULL CHECK (locale IN ('ru', 'en')),
  name     TEXT NOT NULL CHECK (name <> ''),
  PRIMARY KEY (genre_id, locale)
);

-- +goose Down
DROP TABLE genre_names;
