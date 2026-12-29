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

// The columns of the batch tables.
const (
	batchColumns = `id, name, reader_ds, writer_ds, reader, writer, setting,` +
		` created_at, updated_at`
	batchItemColumns = `id, batch_id, seq, source, target, write_mode,` +
		` where_clause, columns`
)

// CreateBatch stores a new batch configuration and returns its id.
//
// The items of the batch are stored as well, their sequence number is the
// position of the item in the list of the batch. The created and the updated
// time of the batch are set to the current time and written back into the
// given batch.
func (s *Store) CreateBatch(b *config.BatchConfig) (int64, error) {
	if b == nil {
		return 0, errors.New("store: the batch is nil")
	}
	reader, writer, setting, err := encodeJob(b.Reader, b.Writer, b.Setting)
	if err != nil {
		return 0, err
	}

	now := time.Now()
	b.CreatedAt = now
	b.UpdatedAt = now

	tx, err := s.db.Begin()
	if err != nil {
		return 0, fmt.Errorf("store: create the batch %q: %w", b.Name, err)
	}
	defer tx.Rollback() //nolint:errcheck // the rollback is a no-op after the commit

	res, err := tx.Exec(`INSERT INTO batches
		(name, reader_ds, writer_ds, reader, writer, setting, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		b.Name, b.ReaderDS, b.WriterDS, reader, writer, setting,
		toUnix(now), toUnix(now))
	if err != nil {
		return 0, fmt.Errorf("store: create the batch %q: %w", b.Name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: create the batch %q: %w", b.Name, err)
	}
	if err := insertBatchItems(tx, id, b.Items); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: create the batch %q: %w", b.Name, err)
	}
	b.ID = id
	return id, nil
}

// UpdateBatch updates the batch configuration with the given id.
//
// The items of the batch are replaced by the items of the given batch, their
// sequence number is the position of the item in the list of the batch. The
// updated time of the batch is set to the current time and written back into
// the given batch.
func (s *Store) UpdateBatch(b *config.BatchConfig) error {
	if b == nil {
		return errors.New("store: the batch is nil")
	}
	if b.ID <= 0 {
		return notFound("batch")
	}
	reader, writer, setting, err := encodeJob(b.Reader, b.Writer, b.Setting)
	if err != nil {
		return err
	}
	now := time.Now()

	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("store: update the batch %d: %w", b.ID, err)
	}
	defer tx.Rollback() //nolint:errcheck // the rollback is a no-op after the commit

	res, err := tx.Exec(`UPDATE batches SET
		name = ?, reader_ds = ?, writer_ds = ?, reader = ?, writer = ?, setting = ?,
		updated_at = ?
		WHERE id = ?`,
		b.Name, b.ReaderDS, b.WriterDS, reader, writer, setting, toUnix(now), b.ID)
	if err != nil {
		return fmt.Errorf("store: update the batch %d: %w", b.ID, err)
	}
	if err := checkAffected(res, "batch", b.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM batch_items WHERE batch_id = ?`, b.ID); err != nil {
		return fmt.Errorf("store: update the batch %d: %w", b.ID, err)
	}
	if err := insertBatchItems(tx, b.ID, b.Items); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: update the batch %d: %w", b.ID, err)
	}
	b.UpdatedAt = now
	return nil
}

// DeleteBatch deletes the batch configuration with the given id.
//
// The items of the batch are deleted as well by the cascade of the foreign
// key of the batch items table.
func (s *Store) DeleteBatch(id int64) error {
	res, err := s.db.Exec(`DELETE FROM batches WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store: delete the batch %d: %w", id, err)
	}
	return checkAffected(res, "batch", id)
}

// GetBatch returns the batch configuration with the given id.
//
// The items of the batch are returned in the order of their sequence number.
func (s *Store) GetBatch(id int64) (*config.BatchConfig, error) {
	row := s.db.QueryRow(`SELECT `+batchColumns+` FROM batches WHERE id = ?`, id)
	batch, err := scanBatch(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("batch")
		}
		return nil, err
	}
	items, err := s.listBatchItems(id)
	if err != nil {
		return nil, err
	}
	batch.Items = items
	return batch, nil
}

// ListBatches returns every batch configuration ordered by id.
//
// The items of every batch are returned in the order of their sequence
// number.
func (s *Store) ListBatches() ([]config.BatchConfig, error) {
	rows, err := s.db.Query(`SELECT ` + batchColumns + ` FROM batches ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("store: list the batches: %w", err)
	}
	defer rows.Close()

	list := []config.BatchConfig{}
	index := map[int64]int{}
	for rows.Next() {
		batch, err := scanBatch(rows)
		if err != nil {
			return nil, err
		}
		index[batch.ID] = len(list)
		list = append(list, *batch)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the batches: %w", err)
	}
	if len(list) == 0 {
		return list, nil
	}

	items, err := s.listAllBatchItems()
	if err != nil {
		return nil, err
	}
	for _, item := range items {
		i, ok := index[item.batchID]
		if !ok {
			continue
		}
		list[i].Items = append(list[i].Items, item.item)
	}
	return list, nil
}

// batchItem is one item of a batch with the id of its batch.
type batchItem struct {
	item    config.BatchItem
	batchID int64
}

// insertBatchItems stores the items of a batch, the sequence number of an
// item is its position in the list.
func insertBatchItems(tx *sql.Tx, batchID int64, items []config.BatchItem) error {
	for i, item := range items {
		cols, err := encodeColumns(item.Columns)
		if err != nil {
			return fmt.Errorf("store: encode the columns of the item %d of the batch %d: %w", i, batchID, err)
		}
		_, err = tx.Exec(`INSERT INTO batch_items
			(batch_id, seq, source, target, write_mode, where_clause, columns)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			batchID, i, item.Source, item.Target, item.WriteMode, item.Where, cols)
		if err != nil {
			return fmt.Errorf("store: store the item %d of the batch %d: %w", i, batchID, err)
		}
	}
	return nil
}

// listBatchItems returns the items of a batch ordered by sequence number.
func (s *Store) listBatchItems(batchID int64) ([]config.BatchItem, error) {
	rows, err := s.db.Query(`SELECT `+batchItemColumns+`
		FROM batch_items WHERE batch_id = ? ORDER BY seq, id`, batchID)
	if err != nil {
		return nil, fmt.Errorf("store: list the items of the batch %d: %w", batchID, err)
	}
	defer rows.Close()

	list := []config.BatchItem{}
	for rows.Next() {
		item, err := scanBatchItem(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the items of the batch %d: %w", batchID, err)
	}
	return list, nil
}

// listAllBatchItems returns the items of every batch ordered by the batch
// and by the sequence number.
func (s *Store) listAllBatchItems() ([]batchItem, error) {
	rows, err := s.db.Query(`SELECT ` + batchItemColumns + `
		FROM batch_items ORDER BY batch_id, seq, id`)
	if err != nil {
		return nil, fmt.Errorf("store: list the items of the batches: %w", err)
	}
	defer rows.Close()

	list := []batchItem{}
	for rows.Next() {
		var (
			item  config.BatchItem
			id    int64
			batch int64
			seq   int
			cols  string
		)
		err := rows.Scan(&id, &batch, &seq, &item.Source, &item.Target,
			&item.WriteMode, &item.Where, &cols)
		if err != nil {
			return nil, fmt.Errorf("store: read the items of the batches: %w", err)
		}
		columns, err := decodeColumns(cols)
		if err != nil {
			return nil, fmt.Errorf("store: decode the columns of the item %d of the batch %d: %w", seq, batch, err)
		}
		item.Columns = columns
		list = append(list, batchItem{item: item, batchID: batch})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the items of the batches: %w", err)
	}
	return list, nil
}

// scanBatch reads one batch row.
func scanBatch(row scanner) (*config.BatchConfig, error) {
	var (
		batch     config.BatchConfig
		reader    string
		writer    string
		setting   string
		createdAt int64
		updatedAt int64
	)
	err := row.Scan(&batch.ID, &batch.Name, &batch.ReaderDS, &batch.WriterDS,
		&reader, &writer, &setting, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("store: read the batch: %w", err)
	}
	if err := decodeJSON(reader, &batch.Reader); err != nil {
		return nil, fmt.Errorf("store: decode the reader of the batch %q: %w", batch.Name, err)
	}
	if err := decodeJSON(writer, &batch.Writer); err != nil {
		return nil, fmt.Errorf("store: decode the writer of the batch %q: %w", batch.Name, err)
	}
	if err := decodeJSON(setting, &batch.Setting); err != nil {
		return nil, fmt.Errorf("store: decode the setting of the batch %q: %w", batch.Name, err)
	}
	batch.CreatedAt = fromUnix(createdAt)
	batch.UpdatedAt = fromUnix(updatedAt)
	return &batch, nil
}

// scanBatchItem reads one batch item row.
func scanBatchItem(row scanner) (*config.BatchItem, error) {
	var (
		item  config.BatchItem
		id    int64
		batch int64
		seq   int
		cols  string
	)
	err := row.Scan(&id, &batch, &seq, &item.Source, &item.Target,
		&item.WriteMode, &item.Where, &cols)
	if err != nil {
		return nil, fmt.Errorf("store: read the batch item: %w", err)
	}
	columns, err := decodeColumns(cols)
	if err != nil {
		return nil, fmt.Errorf("store: decode the columns of the item %d of the batch %d: %w", seq, batch, err)
	}
	item.Columns = columns
	return &item, nil
}
