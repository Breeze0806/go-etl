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

package conn

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	_ "github.com/mattn/go-sqlite3"
)

func sqliteSource(t *testing.T) *config.DataSource {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE orders (id INTEGER, name TEXT)`); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`CREATE TABLE customers (id INTEGER, email TEXT)`); err != nil {
		t.Fatal(err)
	}
	return &config.DataSource{
		Name:     "local",
		Type:     config.DataSourceSQLite3,
		FilePath: path,
	}
}

func TestTestConnectionSQLite3(t *testing.T) {
	ds := sqliteSource(t)
	if err := TestConnection(context.Background(), ds); err != nil {
		t.Fatalf("TestConnection: %v", err)
	}
}

func TestTestConnectionFails(t *testing.T) {
	ds := &config.DataSource{
		Type:     config.DataSourceSQLite3,
		FilePath: filepath.Join(t.TempDir(), "missing", "test.db"),
	}
	if err := TestConnection(context.Background(), ds); err == nil {
		t.Error("TestConnection returned no error for a missing file")
	}
}
