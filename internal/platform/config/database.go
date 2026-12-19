package config

import (
	"errors"
	"net/url"
	"strings"
)

var ErrInvalidDatabaseURL = errors.New("DB_URL must use postgres://, postgresql://, or sqlite://")

type Database struct {
	Driver string
	URL    string
}

// DatabaseFromURL selects the database driver from the DB_URL scheme.
func DatabaseFromURL(raw string) (Database, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" {
		return Database{}, ErrInvalidDatabaseURL
	}
	switch strings.ToLower(u.Scheme) {
	case "postgres", "postgresql":
		if u.Host == "" {
			return Database{}, ErrInvalidDatabaseURL
		}
		return Database{Driver: "pgx", URL: raw}, nil
	case "sqlite", "sqlite3":
		if u.Opaque == "" && u.Host == "" && u.Path == "" && raw != "sqlite://:memory:" {
			return Database{}, ErrInvalidDatabaseURL
		}
		dsn := strings.TrimSpace(raw)
		if strings.HasPrefix(dsn, "sqlite://") {
			dsn = strings.TrimPrefix(dsn, "sqlite://")
		}
		if strings.HasPrefix(dsn, "sqlite3://") {
			dsn = strings.TrimPrefix(dsn, "sqlite3://")
		}
		if dsn == ":memory:" {
			dsn = "file::memory:?cache=shared"
		}
		return Database{Driver: "sqlite", URL: dsn}, nil
	default:
		return Database{}, ErrInvalidDatabaseURL
	}
}
