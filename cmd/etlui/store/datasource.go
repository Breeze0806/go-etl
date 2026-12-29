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
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
)

// The columns of the data source table.
const dataSourceColumns = `id, name, type, host, port, username, password,` +
	` db_name, schema_name, file_path, extra, created_at, updated_at`

// scanner reads the columns of one row.
type scanner interface {
	Scan(dest ...any) error
}

// CreateDataSource stores a new data source and returns its id.
//
// The created and the updated time of the data source are set to the
// current time and written back into the given data source.
func (s *Store) CreateDataSource(ds *config.DataSource) (int64, error) {
	if ds == nil {
		return 0, errors.New("store: the data source is nil")
	}
	if ds.Name == "" {
		return 0, errors.New("store: the name of the data source is empty")
	}
	extra, err := encodeExtra(ds.Extra)
	if err != nil {
		return 0, fmt.Errorf("store: encode the extra options of the data source %q: %w", ds.Name, err)
	}
	exists, err := s.dataSourceNameExists(ds.Name)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, alreadyExists("data source", ds.Name)
	}

	now := time.Now()
	ds.CreatedAt = now
	ds.UpdatedAt = now

	res, err := s.db.Exec(`INSERT INTO data_sources
		(name, type, host, port, username, password, db_name, schema_name, file_path, extra, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		ds.Name, string(ds.Type), ds.Host, ds.Port, ds.Username, ds.Password,
		ds.Database, ds.Schema, ds.FilePath, extra, toUnix(now), toUnix(now))
	if err != nil {
		if isUniqueViolation(err) {
			return 0, alreadyExists("data source", ds.Name)
		}
		return 0, fmt.Errorf("store: create the data source %q: %w", ds.Name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: create the data source %q: %w", ds.Name, err)
	}
	ds.ID = id
	return id, nil
}

// UpdateDataSource updates the data source with the given id.
//
// The updated time of the data source is set to the current time and written
// back into the given data source.
func (s *Store) UpdateDataSource(ds *config.DataSource) error {
	if ds == nil {
		return errors.New("store: the data source is nil")
	}
	if ds.ID <= 0 {
		return notFound("data source")
	}
	extra, err := encodeExtra(ds.Extra)
	if err != nil {
		return fmt.Errorf("store: encode the extra options of the data source %q: %w", ds.Name, err)
	}
	now := time.Now()
	res, err := s.db.Exec(`UPDATE data_sources SET
		name = ?, type = ?, host = ?, port = ?, username = ?, password = ?,
		db_name = ?, schema_name = ?, file_path = ?, extra = ?, updated_at = ?
		WHERE id = ?`,
		ds.Name, string(ds.Type), ds.Host, ds.Port, ds.Username, ds.Password,
		ds.Database, ds.Schema, ds.FilePath, extra, toUnix(now), ds.ID)
	if err != nil {
		if isUniqueViolation(err) {
			return alreadyExists("data source", ds.Name)
		}
		return fmt.Errorf("store: update the data source %d: %w", ds.ID, err)
	}
	if err := checkAffected(res, "data source", ds.ID); err != nil {
		return err
	}
	ds.UpdatedAt = now
	return nil
}

// DeleteDataSource deletes the data source with the given id.
func (s *Store) DeleteDataSource(id int64) error {
	res, err := s.db.Exec(`DELETE FROM data_sources WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store: delete the data source %d: %w", id, err)
	}
	return checkAffected(res, "data source", id)
}

// GetDataSource returns the data source with the given id.
func (s *Store) GetDataSource(id int64) (*config.DataSource, error) {
	row := s.db.QueryRow(`SELECT `+dataSourceColumns+` FROM data_sources WHERE id = ?`, id)
	ds, err := scanDataSource(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("data source")
		}
		return nil, err
	}
	return ds, nil
}

// ListDataSources returns every data source ordered by id.
func (s *Store) ListDataSources() ([]config.DataSource, error) {
	rows, err := s.db.Query(`SELECT ` + dataSourceColumns + ` FROM data_sources ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("store: list the data sources: %w", err)
	}
	defer rows.Close()

	list := []config.DataSource{}
	for rows.Next() {
		ds, err := scanDataSource(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *ds)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the data sources: %w", err)
	}
	return list, nil
}

// dataSourceNameExists reports whether a data source with the given name
// exists.
func (s *Store) dataSourceNameExists(name string) (bool, error) {
	var id int64
	err := s.db.QueryRow(`SELECT id FROM data_sources WHERE name = ?`, name).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("store: look for the data source %q: %w", name, err)
	}
	return true, nil
}

// scanDataSource reads one data source row.
func scanDataSource(row scanner) (*config.DataSource, error) {
	var (
		ds        config.DataSource
		dsType    string
		extra     string
		createdAt int64
		updatedAt int64
	)
	err := row.Scan(&ds.ID, &ds.Name, &dsType, &ds.Host, &ds.Port, &ds.Username,
		&ds.Password, &ds.Database, &ds.Schema, &ds.FilePath, &extra,
		&createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("store: read the data source: %w", err)
	}
	ds.Type = config.DataSourceType(dsType)
	ds.CreatedAt = fromUnix(createdAt)
	ds.UpdatedAt = fromUnix(updatedAt)
	options, err := decodeExtra(extra)
	if err != nil {
		return nil, fmt.Errorf("store: decode the extra options of the data source %q: %w", ds.Name, err)
	}
	ds.Extra = options
	return &ds, nil
}

// checkAffected returns the not found error when the statement did not
// change any row.
func checkAffected(res sql.Result, entity string, id int64) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("store: update the %s %d: %w", entity, id, err)
	}
	if n == 0 {
		return notFound(entity)
	}
	return nil
}
