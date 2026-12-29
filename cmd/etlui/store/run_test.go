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

func TestRunLifecycle(t *testing.T) {
	tests := []struct {
		name string
		run  *config.Run
	}{
		{
			name: "run of a job",
			run: &config.Run{
				Kind:   config.RunKindJob,
				RefID:  1,
				Name:   "job run",
				Status: config.RunPending,
				Total:  3,
			},
		},
		{
			name: "finished run of a batch",
			run: &config.Run{
				Kind:        config.RunKindBatch,
				RefID:       2,
				Name:        "batch run",
				Status:      config.RunCompleted,
				Total:       10,
				Done:        10,
				RowsRead:    100,
				RowsWritten: 100,
				LogPath:     "/tmp/run.log",
				StartedAt:   time.Now().Add(-time.Minute),
				FinishedAt:  time.Now(),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			run := *tt.run

			id, err := s.CreateRun(&run)
			if err != nil {
				t.Fatalf("create the run: %v", err)
			}
			if id <= 0 {
				t.Fatalf("the id of the run is %d, want a positive id", id)
			}
			if run.ID != id {
				t.Errorf("the id of the run is %d, want %d", run.ID, id)
			}
			if run.CreatedAt.IsZero() {
				t.Error("the created time of the run is not set")
			}

			got, err := s.GetRun(id)
			if err != nil {
				t.Fatalf("get the run: %v", err)
			}
			checkRun(t, got, &run)

			list, err := s.ListRuns(0)
			if err != nil {
				t.Fatalf("list the runs: %v", err)
			}
			if len(list) != 1 {
				t.Fatalf("the store holds %d runs, want 1", len(list))
			}
			checkRun(t, &list[0], &run)

			// The update replaces the counters and the status of the run.
			updated := run
			updated.Status = config.RunFailed
			updated.Done = 2
			updated.Failed = 1
			updated.RowsRead = 50
			updated.RowsWritten = 20
			updated.Error = "connection refused"
			updated.LogPath = "/tmp/failed.log"
			updated.StartedAt = time.Now().Add(-time.Second)
			updated.FinishedAt = time.Now()
			if err := s.UpdateRun(&updated); err != nil {
				t.Fatalf("update the run: %v", err)
			}
			got, err = s.GetRun(id)
			if err != nil {
				t.Fatalf("get the updated run: %v", err)
			}
			checkRun(t, got, &updated)
			if !sameTime(got.CreatedAt, run.CreatedAt) {
				t.Errorf("the created time of the run is %v, want %v", got.CreatedAt, run.CreatedAt)
			}
		})
	}
}

// checkRun compares the fields of a run.
func checkRun(t *testing.T, got, want *config.Run) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("the id of the run is %d, want %d", got.ID, want.ID)
	}
	if got.Kind != want.Kind {
		t.Errorf("the kind of the run is %q, want %q", got.Kind, want.Kind)
	}
	if got.RefID != want.RefID {
		t.Errorf("the reference of the run is %d, want %d", got.RefID, want.RefID)
	}
	if got.Name != want.Name {
		t.Errorf("the name of the run is %q, want %q", got.Name, want.Name)
	}
	if got.Status != want.Status {
		t.Errorf("the status of the run is %q, want %q", got.Status, want.Status)
	}
	if got.Total != want.Total {
		t.Errorf("the total of the run is %d, want %d", got.Total, want.Total)
	}
	if got.Done != want.Done {
		t.Errorf("the done count of the run is %d, want %d", got.Done, want.Done)
	}
	if got.Failed != want.Failed {
		t.Errorf("the failed count of the run is %d, want %d", got.Failed, want.Failed)
	}
	if got.RowsRead != want.RowsRead {
		t.Errorf("the read rows of the run are %d, want %d", got.RowsRead, want.RowsRead)
	}
	if got.RowsWritten != want.RowsWritten {
		t.Errorf("the written rows of the run are %d, want %d", got.RowsWritten, want.RowsWritten)
	}
	if got.Error != want.Error {
		t.Errorf("the error of the run is %q, want %q", got.Error, want.Error)
	}
	if got.LogPath != want.LogPath {
		t.Errorf("the log path of the run is %q, want %q", got.LogPath, want.LogPath)
	}
	if !sameTime(got.StartedAt, want.StartedAt) {
		t.Errorf("the started time of the run is %v, want %v", got.StartedAt, want.StartedAt)
	}
	if !sameTime(got.FinishedAt, want.FinishedAt) {
		t.Errorf("the finished time of the run is %v, want %v", got.FinishedAt, want.FinishedAt)
	}
	if !sameTime(got.CreatedAt, want.CreatedAt) {
		t.Errorf("the created time of the run is %v, want %v", got.CreatedAt, want.CreatedAt)
	}
}

func TestRunTimeIsZeroWhenUnset(t *testing.T) {
	s := newTestStore(t)
	run := config.Run{Kind: config.RunKindJob, RefID: 1, Name: "run", Status: config.RunPending}

	id, err := s.CreateRun(&run)
	if err != nil {
		t.Fatalf("create the run: %v", err)
	}
	got, err := s.GetRun(id)
	if err != nil {
		t.Fatalf("get the run: %v", err)
	}
	if !got.StartedAt.IsZero() {
		t.Errorf("the started time of the run is %v, want the zero time", got.StartedAt)
	}
	if !got.FinishedAt.IsZero() {
		t.Errorf("the finished time of the run is %v, want the zero time", got.FinishedAt)
	}
}

func TestRunListOrderAndLimit(t *testing.T) {
	s := newTestStore(t)

	for i, name := range []string{"first", "second", "third"} {
		run := config.Run{
			Kind:   config.RunKindJob,
			RefID:  int64(i),
			Name:   name,
			Status: config.RunPending,
		}
		if _, err := s.CreateRun(&run); err != nil {
			t.Fatalf("create the run %q: %v", name, err)
		}
		// The runs are created one after the other, so the creation time
		// of every run is different.
		time.Sleep(time.Millisecond)
	}

	list, err := s.ListRuns(0)
	if err != nil {
		t.Fatalf("list the runs: %v", err)
	}
	if len(list) != 3 {
		t.Fatalf("the store holds %d runs, want 3", len(list))
	}
	// The newest run comes first.
	if list[0].Name != "third" || list[1].Name != "second" || list[2].Name != "first" {
		t.Errorf("the runs are %q %q %q, want third second first",
			list[0].Name, list[1].Name, list[2].Name)
	}

	limited, err := s.ListRuns(2)
	if err != nil {
		t.Fatalf("list the runs: %v", err)
	}
	if len(limited) != 2 {
		t.Fatalf("the store returned %d runs, want 2", len(limited))
	}
	if limited[0].Name != "third" || limited[1].Name != "second" {
		t.Errorf("the runs are %q %q, want third second", limited[0].Name, limited[1].Name)
	}
}

func TestRunItems(t *testing.T) {
	s := newTestStore(t)
	run := config.Run{Kind: config.RunKindBatch, RefID: 1, Name: "run", Status: config.RunRunning}

	id, err := s.CreateRun(&run)
	if err != nil {
		t.Fatalf("create the run: %v", err)
	}

	items := []config.RunItem{
		{RunID: id, Seq: 2, Source: "table2", Target: "table2_copy", Status: config.RunCompleted, RowsRead: 20, RowsWritten: 20},
		{RunID: id, Seq: 0, Source: "table0", Target: "table0_copy", Status: config.RunCompleted, RowsRead: 10, RowsWritten: 10},
		{RunID: id, Seq: 1, Source: "table1", Target: "table1_copy", Status: config.RunFailed, RowsRead: 5, Error: "connection refused"},
	}
	for i := range items {
		itemID, err := s.RecordRunItem(&items[i])
		if err != nil {
			t.Fatalf("record the run item %d: %v", i, err)
		}
		if itemID <= 0 {
			t.Fatalf("the id of the run item %d is %d, want a positive id", i, itemID)
		}
		if items[i].ID != itemID {
			t.Errorf("the id of the run item %d is %d, want %d", i, items[i].ID, itemID)
		}
	}

	got, err := s.ListRunItems(id)
	if err != nil {
		t.Fatalf("list the run items: %v", err)
	}
	if len(got) != len(items) {
		t.Fatalf("the run holds %d items, want %d", len(got), len(items))
	}
	// The items are ordered by their sequence number.
	want := []config.RunItem{items[1], items[2], items[0]}
	for i := range want {
		if got[i].Seq != want[i].Seq {
			t.Errorf("the sequence number of the item %d is %d, want %d", i, got[i].Seq, want[i].Seq)
		}
		if got[i].Source != want[i].Source {
			t.Errorf("the source of the item %d is %q, want %q", i, got[i].Source, want[i].Source)
		}
		if got[i].Target != want[i].Target {
			t.Errorf("the target of the item %d is %q, want %q", i, got[i].Target, want[i].Target)
		}
		if got[i].Status != want[i].Status {
			t.Errorf("the status of the item %d is %q, want %q", i, got[i].Status, want[i].Status)
		}
		if got[i].RowsRead != want[i].RowsRead {
			t.Errorf("the read rows of the item %d are %d, want %d", i, got[i].RowsRead, want[i].RowsRead)
		}
		if got[i].RowsWritten != want[i].RowsWritten {
			t.Errorf("the written rows of the item %d are %d, want %d", i, got[i].RowsWritten, want[i].RowsWritten)
		}
		if got[i].Error != want[i].Error {
			t.Errorf("the error of the item %d is %q, want %q", i, got[i].Error, want[i].Error)
		}
		if got[i].RunID != id {
			t.Errorf("the run of the item %d is %d, want %d", i, got[i].RunID, id)
		}
	}

	// The items of another run are not returned.
	other, err := s.ListRunItems(id + 100)
	if err != nil {
		t.Fatalf("list the run items: %v", err)
	}
	if len(other) != 0 {
		t.Errorf("the run holds %d items, want 0", len(other))
	}
}

func TestRunItemCascadeDelete(t *testing.T) {
	s := newTestStore(t)
	run := config.Run{Kind: config.RunKindBatch, RefID: 1, Name: "run", Status: config.RunRunning}

	id, err := s.CreateRun(&run)
	if err != nil {
		t.Fatalf("create the run: %v", err)
	}
	item := config.RunItem{RunID: id, Seq: 0, Source: "table0", Target: "table0_copy", Status: config.RunCompleted}
	if _, err := s.RecordRunItem(&item); err != nil {
		t.Fatalf("record the run item: %v", err)
	}

	if _, err := s.db.Exec(`DELETE FROM runs WHERE id = ?`, id); err != nil {
		t.Fatalf("delete the run: %v", err)
	}

	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM run_items WHERE run_id = ?`, id).
		Scan(&count); err != nil {
		t.Fatalf("count the run items: %v", err)
	}
	if count != 0 {
		t.Errorf("the run holds %d items, want 0", count)
	}
}

func TestRunNotFound(t *testing.T) {
	s := newTestStore(t)

	if _, err := s.GetRun(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("getting a missing run returned %v, want %v", err, ErrNotFound)
	}
	if err := s.UpdateRun(&config.Run{ID: 42}); !errors.Is(err, ErrNotFound) {
		t.Errorf("updating a missing run returned %v, want %v", err, ErrNotFound)
	}
}
