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

// The columns of the run tables.
const (
	runColumns = `id, kind, ref_id, name, status, total, done, failed,` +
		` rows_read, rows_written, error, log_path, started_at, finished_at, created_at`
	runItemColumns = `id, run_id, seq, source, target, status, rows_read,` +
		` rows_written, error`
)

// CreateRun stores a new synchronization run and returns its id.
//
// The created time of the run is set to the current time and written back
// into the given run. The started and the finished time of the run are kept
// as they are, so the caller decides when the run starts and ends.
func (s *Store) CreateRun(r *config.Run) (int64, error) {
	if r == nil {
		return 0, errors.New("store: the run is nil")
	}
	now := time.Now()
	r.CreatedAt = now

	res, err := s.db.Exec(`INSERT INTO runs
		(kind, ref_id, name, status, total, done, failed, rows_read, rows_written,
		 error, log_path, started_at, finished_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		string(r.Kind), r.RefID, r.Name, string(r.Status), r.Total, r.Done,
		r.Failed, r.RowsRead, r.RowsWritten, r.Error, r.LogPath,
		toUnix(r.StartedAt), toUnix(r.FinishedAt), toUnix(now))
	if err != nil {
		return 0, fmt.Errorf("store: create the run %q: %w", r.Name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: create the run %q: %w", r.Name, err)
	}
	r.ID = id
	return id, nil
}

// UpdateRun updates the synchronization run with the given id.
//
// The created time of the run is kept, every other field is replaced by the
// value of the given run.
func (s *Store) UpdateRun(r *config.Run) error {
	if r == nil {
		return errors.New("store: the run is nil")
	}
	if r.ID <= 0 {
		return notFound("run")
	}
	res, err := s.db.Exec(`UPDATE runs SET
		kind = ?, ref_id = ?, name = ?, status = ?, total = ?, done = ?, failed = ?,
		rows_read = ?, rows_written = ?, error = ?, log_path = ?, started_at = ?,
		finished_at = ?
		WHERE id = ?`,
		string(r.Kind), r.RefID, r.Name, string(r.Status), r.Total, r.Done,
		r.Failed, r.RowsRead, r.RowsWritten, r.Error, r.LogPath,
		toUnix(r.StartedAt), toUnix(r.FinishedAt), r.ID)
	if err != nil {
		return fmt.Errorf("store: update the run %d: %w", r.ID, err)
	}
	return checkAffected(res, "run", r.ID)
}

// GetRun returns the synchronization run with the given id.
func (s *Store) GetRun(id int64) (*config.Run, error) {
	row := s.db.QueryRow(`SELECT `+runColumns+` FROM runs WHERE id = ?`, id)
	run, err := scanRun(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("run")
		}
		return nil, err
	}
	return run, nil
}

// ListRuns returns the synchronization runs ordered by the creation time,
// the newest run comes first.
//
// A limit of zero or less returns every run.
func (s *Store) ListRuns(limit int) ([]config.Run, error) {
	query := `SELECT ` + runColumns + ` FROM runs ORDER BY created_at DESC, id DESC`
	var args []any
	if limit > 0 {
		query += ` LIMIT ?`
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: list the runs: %w", err)
	}
	defer rows.Close()

	list := []config.Run{}
	for rows.Next() {
		run, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the runs: %w", err)
	}
	return list, nil
}

// RecordRunItem stores the result of one table pair of a run and returns its
// id.
//
// The id of the item is written back into the given item.
func (s *Store) RecordRunItem(item *config.RunItem) (int64, error) {
	if item == nil {
		return 0, errors.New("store: the run item is nil")
	}
	res, err := s.db.Exec(`INSERT INTO run_items
		(run_id, seq, source, target, status, rows_read, rows_written, error)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		item.RunID, item.Seq, item.Source, item.Target, string(item.Status),
		item.RowsRead, item.RowsWritten, item.Error)
	if err != nil {
		return 0, fmt.Errorf("store: create the run item %d of the run %d: %w", item.Seq, item.RunID, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: create the run item %d of the run %d: %w", item.Seq, item.RunID, err)
	}
	item.ID = id
	return id, nil
}

// ListRunItems returns the per item results of a run, ordered by Seq.
func (s *Store) ListRunItems(runID int64) ([]config.RunItem, error) {
	rows, err := s.db.Query(`SELECT `+runItemColumns+`
		FROM run_items WHERE run_id = ? ORDER BY seq, id`, runID)
	if err != nil {
		return nil, fmt.Errorf("store: list the items of the run %d: %w", runID, err)
	}
	defer rows.Close()

	list := []config.RunItem{}
	for rows.Next() {
		item, err := scanRunItem(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the items of the run %d: %w", runID, err)
	}
	return list, nil
}

// scanRun reads one run row.
func scanRun(row scanner) (*config.Run, error) {
	var (
		run        config.Run
		kind       string
		status     string
		startedAt  int64
		finishedAt int64
		createdAt  int64
	)
	err := row.Scan(&run.ID, &kind, &run.RefID, &run.Name, &status, &run.Total,
		&run.Done, &run.Failed, &run.RowsRead, &run.RowsWritten, &run.Error,
		&run.LogPath, &startedAt, &finishedAt, &createdAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("store: read the run: %w", err)
	}
	run.Kind = config.RunKind(kind)
	run.Status = config.RunStatus(status)
	run.StartedAt = fromUnix(startedAt)
	run.FinishedAt = fromUnix(finishedAt)
	run.CreatedAt = fromUnix(createdAt)
	return &run, nil
}

// scanRunItem reads one run item row.
func scanRunItem(row scanner) (*config.RunItem, error) {
	var (
		item  config.RunItem
		id    int64
		runID int64
		seq   int
		state string
	)
	err := row.Scan(&id, &runID, &seq, &item.Source, &item.Target, &state,
		&item.RowsRead, &item.RowsWritten, &item.Error)
	if err != nil {
		return nil, fmt.Errorf("store: read the run item: %w", err)
	}
	item.ID = id
	item.RunID = runID
	item.Seq = seq
	item.Status = config.RunStatus(state)
	return &item, nil
}
