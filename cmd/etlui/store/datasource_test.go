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
	"errors"
	"testing"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
)

// checkDataSource compares the fields of a data source.
func checkDataSource(t *testing.T, got, want *config.DataSource) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("the id of the data source is %d, want %d", got.ID, want.ID)
	}
	if got.Name != want.Name {
		t.Errorf("the name of the data source is %q, want %q", got.Name, want.Name)
	}
	if got.Type != want.Type {
		t.Errorf("the type of the data source is %q, want %q", got.Type, want.Type)
	}
	if got.Host != want.Host {
		t.Errorf("the host of the data source is %q, want %q", got.Host, want.Host)
	}
	if got.Port != want.Port {
		t.Errorf("the port of the data source is %d, want %d", got.Port, want.Port)
	}
	if got.Username != want.Username {
		t.Errorf("the user name of the data source is %q, want %q", got.Username, want.Username)
	}
	if got.Password != want.Password {
		t.Errorf("the password of the data source is %q, want %q", got.Password, want.Password)
	}
	if got.Database != want.Database {
		t.Errorf("the database of the data source is %q, want %q", got.Database, want.Database)
	}
	if got.Schema != want.Schema {
		t.Errorf("the schema of the data source is %q, want %q", got.Schema, want.Schema)
	}
	if got.FilePath != want.FilePath {
		t.Errorf("the file path of the data source is %q, want %q", got.FilePath, want.FilePath)
	}
	if len(got.Extra) != len(want.Extra) {
		t.Errorf("the extra options of the data source are %v, want %v", got.Extra, want.Extra)
	}
	for k, v := range want.Extra {
		if got.Extra[k] != v {
			t.Errorf("the extra option %q of the data source is %q, want %q", k, got.Extra[k], v)
		}
	}
}

func TestDataSourceLifecycle(t *testing.T) {
	tests := []struct {
		name string
		ds   *config.DataSource
	}{
		{
			name: "mysql data source",
			ds: &config.DataSource{
				Name:     "mysql",
				Type:     config.DataSourceMySQL,
				Host:     "127.0.0.1",
				Port:     3306,
				Username: "root",
				Password: "123456",
				Database: "test",
				Extra:    map[string]string{"charset": "utf8mb4"},
			},
		},
		{
			name: "postgres data source with a schema",
			ds: &config.DataSource{
				Name:     "postgres",
				Type:     config.DataSourcePostgres,
				Host:     "127.0.0.1",
				Port:     5432,
				Username: "postgres",
				Password: "postgres",
				Database: "test",
				Schema:   "public",
			},
		},
		{
			name: "csv file data source",
			ds: &config.DataSource{
				Name:     "csv",
				Type:     config.DataSourceCSV,
				FilePath: "/tmp/data.csv",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			ds := *tt.ds

			id, err := s.CreateDataSource(&ds)
			if err != nil {
				t.Fatalf("create the data source: %v", err)
			}
			if id <= 0 {
				t.Fatalf("the id of the data source is %d, want a positive id", id)
			}
			if ds.ID != id {
				t.Errorf("the id of the data source is %d, want %d", ds.ID, id)
			}
			if ds.CreatedAt.IsZero() {
				t.Error("the created time of the data source is not set")
			}
			if ds.UpdatedAt.IsZero() {
				t.Error("the updated time of the data source is not set")
			}

			got, err := s.GetDataSource(id)
			if err != nil {
				t.Fatalf("get the data source: %v", err)
			}
			want := ds
			checkDataSource(t, got, &want)

			list, err := s.ListDataSources()
			if err != nil {
				t.Fatalf("list the data sources: %v", err)
			}
			if len(list) != 1 {
				t.Fatalf("the store holds %d data sources, want 1", len(list))
			}
			checkDataSource(t, &list[0], &want)

			// The update replaces every field of the data source.
			updated := ds
			updated.Name = "renamed"
			updated.Host = "192.168.0.1"
			updated.Port = 3307
			updated.Database = "other"
			updated.Schema = "public"
			updated.FilePath = "/tmp/other.csv"
			updated.Extra = map[string]string{"charset": "utf8"}
			before := time.Now().Add(-time.Second)
			if err := s.UpdateDataSource(&updated); err != nil {
				t.Fatalf("update the data source: %v", err)
			}
			if updated.UpdatedAt.Before(before) {
				t.Errorf("the updated time of the data source is %v, want a recent time",
					updated.UpdatedAt)
			}
			got, err = s.GetDataSource(id)
			if err != nil {
				t.Fatalf("get the updated data source: %v", err)
			}
			checkDataSource(t, got, &updated)
			if !sameTime(got.CreatedAt, ds.CreatedAt) {
				t.Errorf("the created time of the data source is %v, want %v",
					got.CreatedAt, ds.CreatedAt)
			}

			if err := s.DeleteDataSource(id); err != nil {
				t.Fatalf("delete the data source: %v", err)
			}
			if _, err := s.GetDataSource(id); !errors.Is(err, ErrNotFound) {
				t.Errorf("getting a deleted data source returned %v, want %v", err, ErrNotFound)
			}
			list, err = s.ListDataSources()
			if err != nil {
				t.Fatalf("list the data sources: %v", err)
			}
			if len(list) != 0 {
				t.Errorf("the store holds %d data sources, want 0", len(list))
			}
		})
	}
}

func TestDataSourceDuplicateName(t *testing.T) {
	s := newTestStore(t)

	ds := config.DataSource{Name: "mysql", Type: config.DataSourceMySQL}
	if _, err := s.CreateDataSource(&ds); err != nil {
		t.Fatalf("create the data source: %v", err)
	}

	dup := config.DataSource{Name: "mysql", Type: config.DataSourcePostgres}
	_, err := s.CreateDataSource(&dup)
	if !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("creating a duplicated data source returned %v, want %v", err, ErrAlreadyExists)
	}

	list, err := s.ListDataSources()
	if err != nil {
		t.Fatalf("list the data sources: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("the store holds %d data sources, want 1", len(list))
	}
}

func TestDataSourceNotFound(t *testing.T) {
	s := newTestStore(t)

	if _, err := s.GetDataSource(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("getting a missing data source returned %v, want %v", err, ErrNotFound)
	}
	if err := s.UpdateDataSource(&config.DataSource{ID: 42}); !errors.Is(err, ErrNotFound) {
		t.Errorf("updating a missing data source returned %v, want %v", err, ErrNotFound)
	}
	if err := s.DeleteDataSource(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting a missing data source returned %v, want %v", err, ErrNotFound)
	}
}

func TestDataSourceExtraJSON(t *testing.T) {
	tests := []struct {
		name  string
		extra map[string]string
	}{
		{name: "no extra options", extra: nil},
		{name: "empty extra options", extra: map[string]string{}},
		{name: "extra options", extra: map[string]string{"charset": "utf8mb4", "collation": "utf8mb4_general_ci"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			ds := config.DataSource{Name: "mysql", Type: config.DataSourceMySQL, Extra: tt.extra}
			id, err := s.CreateDataSource(&ds)
			if err != nil {
				t.Fatalf("create the data source: %v", err)
			}

			var stored string
			if err := s.db.QueryRow(`SELECT extra FROM data_sources WHERE id = ?`, id).
				Scan(&stored); err != nil {
				t.Fatalf("read the extra options: %v", err)
			}
			var object map[string]string
			if err := decodeJSON(stored, &object); err != nil {
				t.Fatalf("decode the extra options %q: %v", stored, err)
			}
			if len(object) != len(tt.extra) {
				t.Errorf("the stored extra options are %v, want %v", object, tt.extra)
			}

			got, err := s.GetDataSource(id)
			if err != nil {
				t.Fatalf("get the data source: %v", err)
			}
			if got.Extra == nil {
				t.Fatal("the extra options of the data source are nil")
			}
			if len(got.Extra) != len(tt.extra) {
				t.Errorf("the extra options of the data source are %v, want %v", got.Extra, tt.extra)
			}
		})
	}
}
