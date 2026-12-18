package config

import "testing"

func TestDatabaseFromURL(t *testing.T) {
	for _, tc := range []struct{ url, driver string }{{"postgres://user:pass@localhost/db", "pgx"}, {"postgresql://localhost/db", "pgx"}, {"sqlite:///tmp/checkout.db", "sqlite"}, {"sqlite://:memory:", "sqlite"}} {
		db, err := DatabaseFromURL(tc.url)
		if err != nil {
			t.Fatalf("%s: %v", tc.url, err)
		}
		if db.Driver != tc.driver {
			t.Fatalf("%s: got %s", tc.url, db.Driver)
		}
	}
}

func TestDatabaseFromURLRejectsUnknownScheme(t *testing.T) {
	if _, err := DatabaseFromURL("mysql://localhost/db"); err != ErrInvalidDatabaseURL {
		t.Fatalf("got %v", err)
	}
}
