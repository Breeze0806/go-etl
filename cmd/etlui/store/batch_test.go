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

// testBatchItems returns the items of a test batch.
func testBatchItems() []config.BatchItem {
	return []config.BatchItem{
		{
			Source:    "table1",
			Target:    "table1_copy",
			WriteMode: "insert",
			Where:     "id > 0",
			Columns:   []string{"id", "name"},
		},
		{
			Source:  "table2",
			Target:  "table2_copy",
			Columns: []string{"id"},
		},
		{
			Source: "table3",
			Target: "table3_copy",
		},
	}
}

// checkBatchItems compares the items of a batch.
func checkBatchItems(t *testing.T, got, want []config.BatchItem) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("the batch holds %d items, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].Source != want[i].Source {
			t.Errorf("the source of the item %d is %q, want %q", i, got[i].Source, want[i].Source)
		}
		if got[i].Target != want[i].Target {
			t.Errorf("the target of the item %d is %q, want %q", i, got[i].Target, want[i].Target)
		}
		if got[i].WriteMode != want[i].WriteMode {
			t.Errorf("the write mode of the item %d is %q, want %q", i, got[i].WriteMode, want[i].WriteMode)
		}
		if got[i].Where != want[i].Where {
			t.Errorf("the where clause of the item %d is %q, want %q", i, got[i].Where, want[i].Where)
		}
		if len(got[i].Columns) != len(want[i].Columns) {
			t.Fatalf("the item %d holds the columns %v, want %v", i, got[i].Columns, want[i].Columns)
		}
		for j := range want[i].Columns {
			if got[i].Columns[j] != want[i].Columns[j] {
				t.Errorf("the column %d of the item %d is %q, want %q",
					j, i, got[i].Columns[j], want[i].Columns[j])
			}
		}
	}
}

func TestBatchLifecycle(t *testing.T) {
	tests := []struct {
		name  string
		items []config.BatchItem
	}{
		{name: "batch without an item", items: nil},
		{name: "batch with the items", items: testBatchItems()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			batch := config.BatchConfig{
				Name:     "batch",
				ReaderDS: 1,
				WriterDS: 2,
				Reader:   testPluginConfig("mysqlreader"),
				Writer:   testPluginConfig("mysqlwriter"),
				Setting:  testJobSetting(),
				Items:    tt.items,
			}

			id, err := s.CreateBatch(&batch)
			if err != nil {
				t.Fatalf("create the batch: %v", err)
			}
			if id <= 0 {
				t.Fatalf("the id of the batch is %d, want a positive id", id)
			}
			if batch.ID != id {
				t.Errorf("the id of the batch is %d, want %d", batch.ID, id)
			}
			if batch.CreatedAt.IsZero() {
				t.Error("the created time of the batch is not set")
			}
			if batch.UpdatedAt.IsZero() {
				t.Error("the updated time of the batch is not set")
			}

			got, err := s.GetBatch(id)
			if err != nil {
				t.Fatalf("get the batch: %v", err)
			}
			if got.Name != batch.Name {
				t.Errorf("the name of the batch is %q, want %q", got.Name, batch.Name)
			}
			if got.ReaderDS != batch.ReaderDS || got.WriterDS != batch.WriterDS {
				t.Errorf("the data sources of the batch are %d and %d, want %d and %d",
					got.ReaderDS, got.WriterDS, batch.ReaderDS, batch.WriterDS)
			}
			if jsonOf(t, got.Reader) != jsonOf(t, batch.Reader) {
				t.Errorf("the reader of the batch is %s, want %s",
					jsonOf(t, got.Reader), jsonOf(t, batch.Reader))
			}
			if jsonOf(t, got.Writer) != jsonOf(t, batch.Writer) {
				t.Errorf("the writer of the batch is %s, want %s",
					jsonOf(t, got.Writer), jsonOf(t, batch.Writer))
			}
			if got.Setting != batch.Setting {
				t.Errorf("the setting of the batch is %v, want %v", got.Setting, batch.Setting)
			}
			checkBatchItems(t, got.Items, tt.items)

			list, err := s.ListBatches()
			if err != nil {
				t.Fatalf("list the batches: %v", err)
			}
			if len(list) != 1 {
				t.Fatalf("the store holds %d batches, want 1", len(list))
			}
			checkBatchItems(t, list[0].Items, tt.items)

			if err := s.DeleteBatch(id); err != nil {
				t.Fatalf("delete the batch: %v", err)
			}
			if _, err := s.GetBatch(id); !errors.Is(err, ErrNotFound) {
				t.Errorf("getting a deleted batch returned %v, want %v", err, ErrNotFound)
			}
			list, err = s.ListBatches()
			if err != nil {
				t.Fatalf("list the batches: %v", err)
			}
			if len(list) != 0 {
				t.Errorf("the store holds %d batches, want 0", len(list))
			}
		})
	}
}

func TestBatchItemOrder(t *testing.T) {
	s := newTestStore(t)
	items := testBatchItems()
	batch := config.BatchConfig{Name: "batch", Items: items}

	id, err := s.CreateBatch(&batch)
	if err != nil {
		t.Fatalf("create the batch: %v", err)
	}

	// The sequence number of an item is its position in the list.
	rows, err := s.db.Query(`SELECT seq, source FROM batch_items
		WHERE batch_id = ? ORDER BY seq`, id)
	if err != nil {
		t.Fatalf("read the batch items: %v", err)
	}
	defer rows.Close()

	seq := 0
	for rows.Next() {
		var (
			gotSeq int
			source string
		)
		if err := rows.Scan(&gotSeq, &source); err != nil {
			t.Fatalf("read the batch item: %v", err)
		}
		if gotSeq != seq {
			t.Errorf("the sequence number of the item %q is %d, want %d", source, gotSeq, seq)
		}
		if seq >= len(items) {
			t.Fatalf("the batch holds more than %d items", len(items))
		}
		if source != items[seq].Source {
			t.Errorf("the item %d is %q, want %q", seq, source, items[seq].Source)
		}
		seq++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read the batch items: %v", err)
	}
	if seq != len(items) {
		t.Errorf("the batch holds %d items, want %d", seq, len(items))
	}
}

func TestBatchItemReplacement(t *testing.T) {
	s := newTestStore(t)
	batch := config.BatchConfig{Name: "batch", Items: testBatchItems()}

	id, err := s.CreateBatch(&batch)
	if err != nil {
		t.Fatalf("create the batch: %v", err)
	}

	// The update replaces the items of the batch.
	updated := batch
	updated.Name = "renamed"
	updated.Items = []config.BatchItem{
		{Source: "other1", Target: "other1_copy", Columns: []string{"a"}},
		{Source: "other2", Target: "other2_copy"},
	}
	before := time.Now().Add(-time.Second)
	if err := s.UpdateBatch(&updated); err != nil {
		t.Fatalf("update the batch: %v", err)
	}
	if updated.UpdatedAt.Before(before) {
		t.Errorf("the updated time of the batch is %v, want a recent time", updated.UpdatedAt)
	}

	got, err := s.GetBatch(id)
	if err != nil {
		t.Fatalf("get the batch: %v", err)
	}
	if got.Name != "renamed" {
		t.Errorf("the name of the batch is %q, want %q", got.Name, "renamed")
	}
	checkBatchItems(t, got.Items, updated.Items)

	// The replaced items are gone, the new ones are stored with their own
	// sequence number.
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM batch_items WHERE batch_id = ?`, id).
		Scan(&count); err != nil {
		t.Fatalf("count the batch items: %v", err)
	}
	if count != len(updated.Items) {
		t.Errorf("the batch holds %d items, want %d", count, len(updated.Items))
	}
	seqs, err := s.listBatchItems(id)
	if err != nil {
		t.Fatalf("list the batch items: %v", err)
	}
	if len(seqs) != len(updated.Items) {
		t.Fatalf("the batch holds %d items, want %d", len(seqs), len(updated.Items))
	}
	for i, item := range seqs {
		if item.Source != updated.Items[i].Source {
			t.Errorf("the item %d is %q, want %q", i, item.Source, updated.Items[i].Source)
		}
	}

	// A batch without items has no item at all.
	empty := updated
	empty.Items = nil
	if err := s.UpdateBatch(&empty); err != nil {
		t.Fatalf("update the batch without an item: %v", err)
	}
	got, err = s.GetBatch(id)
	if err != nil {
		t.Fatalf("get the batch: %v", err)
	}
	if len(got.Items) != 0 {
		t.Errorf("the batch holds %d items, want 0", len(got.Items))
	}
}

func TestBatchCascadeDelete(t *testing.T) {
	tests := []struct {
		name   string
		delete func(t *testing.T, s *Store, id int64)
	}{
		{
			name: "delete the batch with the store",
			delete: func(t *testing.T, s *Store, id int64) {
				t.Helper()
				if err := s.DeleteBatch(id); err != nil {
					t.Fatalf("delete the batch: %v", err)
				}
			},
		},
		{
			name: "delete the batch with sql",
			delete: func(t *testing.T, s *Store, id int64) {
				t.Helper()
				if _, err := s.db.Exec(`DELETE FROM batches WHERE id = ?`, id); err != nil {
					t.Fatalf("delete the batch: %v", err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			batch := config.BatchConfig{Name: "batch", Items: testBatchItems()}

			id, err := s.CreateBatch(&batch)
			if err != nil {
				t.Fatalf("create the batch: %v", err)
			}

			tt.delete(t, s, id)

			// The foreign key of the batch items cascades the delete.
			var count int
			if err := s.db.QueryRow(`SELECT COUNT(*) FROM batch_items WHERE batch_id = ?`, id).
				Scan(&count); err != nil {
				t.Fatalf("count the batch items: %v", err)
			}
			if count != 0 {
				t.Errorf("the batch holds %d items, want 0", count)
			}
		})
	}
}

func TestBatchNotFound(t *testing.T) {
	s := newTestStore(t)

	if _, err := s.GetBatch(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("getting a missing batch returned %v, want %v", err, ErrNotFound)
	}
	if err := s.UpdateBatch(&config.BatchConfig{ID: 42}); !errors.Is(err, ErrNotFound) {
		t.Errorf("updating a missing batch returned %v, want %v", err, ErrNotFound)
	}
	if err := s.DeleteBatch(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting a missing batch returned %v, want %v", err, ErrNotFound)
	}
}
