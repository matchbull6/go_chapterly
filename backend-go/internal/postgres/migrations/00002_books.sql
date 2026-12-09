-- +goose Up
CREATE TABLE series (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  owner_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  title        TEXT NOT NULL COLLATE "und-x-icu",
  description  TEXT NOT NULL DEFAULT '',
  is_completed BOOLEAN NOT NULL DEFAULT false,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX series_owner_id_idx ON series (owner_id);

CREATE TABLE books (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  public_id         BIGINT UNIQUE,
  title             TEXT NOT NULL COLLATE "und-x-icu",
  description       TEXT NOT NULL DEFAULT '',
  cover_key         TEXT,
  tags              TEXT[] NOT NULL DEFAULT '{}',
  language          TEXT NOT NULL CHECK (language ~ '^[a-z]{2}$'),
  original_language TEXT,
  format            TEXT NOT NULL DEFAULT 'ebook'
                    CHECK (format IN ('ebook', 'audiobook')),
  form              TEXT NOT NULL DEFAULT 'novel'
                    CHECK (form IN ('novel', 'novella', 'story', 'story_collection',
                                    'poetry_collection')),
  status            TEXT NOT NULL DEFAULT 'in_progress'
                    CHECK (status IN ('in_progress', 'completed', 'paused')),
  is_published      BOOLEAN NOT NULL DEFAULT false,
  is_hidden         BOOLEAN NOT NULL DEFAULT false,
  is_exclusive      BOOLEAN NOT NULL DEFAULT false,
  is_18_plus        BOOLEAN NOT NULL DEFAULT false,
  is_ai_generated   BOOLEAN NOT NULL DEFAULT false,
  download_access   TEXT NOT NULL DEFAULT 'all'
                    CHECK (download_access IN ('all', 'none')),
  price             INT CHECK (price IS NULL OR price > 0),

  published_at      TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

  CONSTRAINT books_original_language_check
    CHECK (original_language ~ '^[a-z]{2}$' AND original_language <> language),
  CONSTRAINT books_published_has_public_id
    CHECK (NOT is_published OR public_id IS NOT NULL),
  CONSTRAINT books_published_at_with_public_id
    CHECK ((public_id IS NULL) = (published_at IS NULL))
);

CREATE SEQUENCE books_public_id_seq OWNED BY books.public_id;

CREATE INDEX books_catalog_idx ON books (updated_at DESC) WHERE is_published AND NOT is_hidden;
CREATE INDEX books_tags_idx    ON books USING GIN (tags);

CREATE TABLE book_authors (
  book_id  UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
  user_id  UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  position SMALLINT NOT NULL CHECK (position >= 0),
  is_owner BOOLEAN NOT NULL DEFAULT false,
  added_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (book_id, user_id),
  UNIQUE (book_id, position)
);

CREATE INDEX book_authors_user_id_idx ON book_authors (user_id);
CREATE UNIQUE INDEX book_authors_one_owner_idx ON book_authors (book_id) WHERE is_owner;

CREATE TABLE book_series (
  book_id   UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
  series_id UUID NOT NULL REFERENCES series (id) ON DELETE CASCADE,
  number    INT CHECK (number > 0),
  position  SMALLINT NOT NULL CHECK (position >= 0),
  PRIMARY KEY (book_id, series_id),
  UNIQUE (book_id, position)
);

CREATE INDEX book_series_series_id_idx ON book_series (series_id, number);

CREATE TABLE genres (
  id        INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  code      TEXT NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9]+(_[a-z0-9]+)*$'),
  parent_id INT REFERENCES genres (id) ON DELETE RESTRICT,
  position  SMALLINT NOT NULL DEFAULT 0 CHECK (position >= 0)
);

CREATE TABLE book_genres (
  book_id  UUID NOT NULL REFERENCES books (id) ON DELETE CASCADE,
  genre_id INT  NOT NULL REFERENCES genres (id) ON DELETE RESTRICT,
  PRIMARY KEY (book_id, genre_id)
);

CREATE INDEX book_genres_genre_id_idx ON book_genres (genre_id);

-- +goose Down
DROP TABLE book_genres;
DROP TABLE genres;
DROP TABLE book_series;
DROP TABLE book_authors;
DROP TABLE books;
DROP TABLE series;
