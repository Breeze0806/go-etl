// Copyright 2020 the go-etl Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package store persists every configuration object of the go-etl desktop UI.
//
// The whole configuration of the application lives in a single SQLite
// database file: the data sources, the single synchronization jobs, the
// batch configurations and the history of the synchronization runs. The
// package only talks to the database, it never imports the user interface
// layer.
package store

import (
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	// The sqlite3 driver registers the "sqlite3" database/sql driver.
	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schemaSQL string

// The sentinel errors of the store.
//
// Every error returned by the store that reports a missing or a duplicated
// record wraps one of them, so the callers can use errors.Is to detect the
// situation.
var (
	// ErrNotFound is returned when the requested record does not exist.
	ErrNotFound = errors.New("not found")
	// ErrAlreadyExists is returned when a record with the same unique name
	// already exists.
	ErrAlreadyExists = errors.New("already exists")
)

// Store is the persistent storage of the application.
type Store struct {
	db   *sql.DB
	path string
}

// Open opens or creates the SQLite database at path and applies the schema.
//
// The schema is applied on every open, so opening a database created by an
// older version of the application adds the missing tables and indexes.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("store: the database path is empty")
	}
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("store: create the database directory %s: %w", dir, err)
		}
	}
	db, err := sql.Open("sqlite3", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("store: open the database %s: %w", path, err)
	}
	// SQLite only serializes the writers, so the store keeps a single
	// connection. It also makes sure that the pragmas of the connection
	// string are applied to every connection of the pool.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: connect to the database %s: %w", path, err)
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: apply the schema of %s: %w", path, err)
	}
	// The connection string already turns the foreign key pragma on for
	// every connection, this call makes sure the connection in use honours
	// it.
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: enable the foreign keys of %s: %w", path, err)
	}
	return &Store{db: db, path: path}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// Path returns the path of the database file of the store.
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

// dsn builds the data source name of the sqlite3 driver.
//
// The foreign key pragma is turned on here because the pragma is a per
// connection setting, and the pool of the database/sql package may open
// more than one connection.
func dsn(path string) string {
	const params = "_foreign_keys=on&_busy_timeout=5000"
	if strings.Contains(path, "?") {
		return path + "&" + params
	}
	return path + "?" + params
}

// notFound returns the not found error of an entity.
func notFound(entity string) error {
	return fmt.Errorf("%s not found: %w", entity, ErrNotFound)
}

// alreadyExists returns the duplicated name error of an entity.
func alreadyExists(entity, name string) error {
	return fmt.Errorf("%s %q already exists: %w", entity, name, ErrAlreadyExists)
}

// isUniqueViolation reports whether the error is the unique constraint
// violation of sqlite3.
func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// toUnix converts a time to the unix seconds stored in the database, the
// zero time is stored as 0.
func toUnix(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

// fromUnix converts the unix seconds of the database to a time, 0 is the
// zero time.
func fromUnix(sec int64) time.Time {
	if sec == 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0)
}

// encodeJSON encodes a value as the JSON text stored in the database.
func encodeJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// decodeJSON decodes the JSON text of the database into a value, an empty
// text leaves the value untouched.
func decodeJSON(text string, v any) error {
	if text == "" {
		return nil
	}
	return json.Unmarshal([]byte(text), v)
}

// encodeExtra encodes the extra options of a data source, a nil map is
// stored as an empty JSON object.
func encodeExtra(extra map[string]string) (string, error) {
	if extra == nil {
		return "{}", nil
	}
	return encodeJSON(extra)
}

// decodeExtra decodes the extra options of a data source, the result is
// never nil.
func decodeExtra(text string) (map[string]string, error) {
	extra := map[string]string{}
	if text == "" || text == "null" {
		return extra, nil
	}
	if err := decodeJSON(text, &extra); err != nil {
		return nil, err
	}
	if extra == nil {
		extra = map[string]string{}
	}
	return extra, nil
}

// encodeColumns encodes the column list of a batch item, a nil list is
// stored as an empty JSON array.
func encodeColumns(cols []string) (string, error) {
	if cols == nil {
		cols = []string{}
	}
	return encodeJSON(cols)
}

// decodeColumns decodes the column list of a batch item, the result is
// never nil.
func decodeColumns(text string) ([]string, error) {
	cols := []string{}
	if text == "" || text == "null" {
		return cols, nil
	}
	if err := decodeJSON(text, &cols); err != nil {
		return nil, err
	}
	if cols == nil {
		cols = []string{}
	}
	return cols, nil
}
