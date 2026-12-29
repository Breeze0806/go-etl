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

package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// newTestStore opens a store on a temporary file database.
func newTestStore(t *testing.T) *Store {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("close the store: %v", err)
		}
	})
	return s
}

// jsonOf renders a value as JSON, the map keys of the JSON objects are
// sorted, so the result of the same value is always the same.
func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal %v: %v", v, err)
	}
	return string(b)
}

// sameTime reports whether two times are the same second, the store keeps
// the times as unix seconds.
func sameTime(got, want time.Time) bool {
	return got.Truncate(time.Second).Equal(want.Truncate(time.Second))
}

func TestOpen(t *testing.T) {
	tests := []struct {
		name string
		path func(t *testing.T) string
	}{
		{
			name: "new database file",
			path: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "test.db")
			},
		},
		{
			name: "database file in a missing directory",
			path: func(t *testing.T) string {
				return filepath.Join(t.TempDir(), "sub", "dir", "test.db")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := tt.path(t)
			s, err := Open(path)
			if err != nil {
				t.Fatalf("open the store: %v", err)
			}
			defer s.Close()

			if _, err := os.Stat(path); err != nil {
				t.Fatalf("the database file %s was not created: %v", path, err)
			}
			if s.Path() != path {
				t.Errorf("the path of the store is %q, want %q", s.Path(), path)
			}
			// The schema is applied on every open.
			if _, err := s.db.Exec(`SELECT 1 FROM data_sources LIMIT 1`); err != nil {
				t.Errorf("the data sources table is missing: %v", err)
			}
		})
	}
}

func TestOpenError(t *testing.T) {
	if _, err := Open(""); err == nil {
		t.Error("opening a store without a path did not fail")
	}
}

func TestOpenTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("open the store: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("close the store: %v", err)
	}
	// Closing a store twice is allowed.
	if err := s.Close(); err != nil {
		t.Errorf("close the store twice: %v", err)
	}

	s, err = Open(path)
	if err != nil {
		t.Fatalf("open the store again: %v", err)
	}
	defer s.Close()
	if _, err := s.db.Exec(`SELECT 1 FROM runs LIMIT 1`); err != nil {
		t.Errorf("the runs table is missing: %v", err)
	}
}

func TestSchema(t *testing.T) {
	s := newTestStore(t)

	tables := []string{
		"data_sources", "jobs", "batches", "batch_items", "runs", "run_items",
	}
	for _, table := range tables {
		var name string
		err := s.db.QueryRow(`SELECT name FROM sqlite_master
			WHERE type = 'table' AND name = ?`, table).Scan(&name)
		if err != nil {
			t.Errorf("the table %s is missing: %v", table, err)
		}
	}

	indexes := []string{"idx_batch_items_batch", "idx_runs_created", "idx_jobs_name"}
	for _, index := range indexes {
		var name string
		err := s.db.QueryRow(`SELECT name FROM sqlite_master
			WHERE type = 'index' AND name = ?`, index).Scan(&name)
		if err != nil {
			t.Errorf("the index %s is missing: %v", index, err)
		}
	}
}

func TestForeignKeysEnabled(t *testing.T) {
	s := newTestStore(t)

	var enabled int
	if err := s.db.QueryRow(`PRAGMA foreign_keys`).Scan(&enabled); err != nil {
		t.Fatalf("read the foreign keys pragma: %v", err)
	}
	if enabled != 1 {
		t.Errorf("the foreign keys pragma is %d, want 1", enabled)
	}
}
