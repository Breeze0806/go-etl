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

// testPluginConfig returns the plugin configuration of the reader or of the
// writer of a test job.
func testPluginConfig(name string) config.PluginConfig {
	return config.PluginConfig{
		Name: name,
		Parameter: map[string]any{
			"username": "root",
			"password": "123456",
			"connection": map[string]any{
				"url": "tcp(127.0.0.1:3306)/test",
				"table": map[string]any{
					"db":     "test",
					"schema": "public",
				},
			},
			"column": []any{"id", "name"},
			"limit":  100,
		},
	}
}

// testJobSetting returns the setting of a test job.
func testJobSetting() config.JobSetting {
	return config.JobSetting{
		BytePerSecond:     1048576,
		RecordPerSecond:   500,
		ChannelCount:      2,
		ErrorLimitRecord:  10,
		ErrorLimitPercent: 0.5,
	}
}

func TestJobLifecycle(t *testing.T) {
	tests := []struct {
		name string
		job  *config.JobConfig
	}{
		{
			name: "mysql to postgres job",
			job: &config.JobConfig{
				Name:     "mysql to postgres",
				ReaderDS: 1,
				WriterDS: 2,
				Reader:   testPluginConfig("mysqlreader"),
				Writer:   testPluginConfig("postgreswriter"),
				Setting:  testJobSetting(),
			},
		},
		{
			name: "job without a plugin parameter",
			job: &config.JobConfig{
				Name:     "csv to xlsx",
				ReaderDS: 3,
				WriterDS: 4,
				Reader:   config.PluginConfig{Name: "csvreader"},
				Writer:   config.PluginConfig{Name: "xlsxwriter"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			job := *tt.job

			id, err := s.CreateJob(&job)
			if err != nil {
				t.Fatalf("create the job: %v", err)
			}
			if id <= 0 {
				t.Fatalf("the id of the job is %d, want a positive id", id)
			}
			if job.ID != id {
				t.Errorf("the id of the job is %d, want %d", job.ID, id)
			}
			if job.CreatedAt.IsZero() {
				t.Error("the created time of the job is not set")
			}
			if job.UpdatedAt.IsZero() {
				t.Error("the updated time of the job is not set")
			}

			got, err := s.GetJob(id)
			if err != nil {
				t.Fatalf("get the job: %v", err)
			}
			checkJob(t, got, &job)

			list, err := s.ListJobs()
			if err != nil {
				t.Fatalf("list the jobs: %v", err)
			}
			if len(list) != 1 {
				t.Fatalf("the store holds %d jobs, want 1", len(list))
			}
			checkJob(t, &list[0], &job)

			// The update replaces every field of the job.
			updated := job
			updated.Name = "renamed"
			updated.ReaderDS = 10
			updated.WriterDS = 20
			updated.Reader = config.PluginConfig{Name: "csvreader"}
			updated.Setting = config.JobSetting{ChannelCount: 4}
			before := time.Now().Add(-time.Second)
			if err := s.UpdateJob(&updated); err != nil {
				t.Fatalf("update the job: %v", err)
			}
			if updated.UpdatedAt.Before(before) {
				t.Errorf("the updated time of the job is %v, want a recent time", updated.UpdatedAt)
			}
			got, err = s.GetJob(id)
			if err != nil {
				t.Fatalf("get the updated job: %v", err)
			}
			checkJob(t, got, &updated)
			if !sameTime(got.CreatedAt, job.CreatedAt) {
				t.Errorf("the created time of the job is %v, want %v", got.CreatedAt, job.CreatedAt)
			}

			if err := s.DeleteJob(id); err != nil {
				t.Fatalf("delete the job: %v", err)
			}
			if _, err := s.GetJob(id); !errors.Is(err, ErrNotFound) {
				t.Errorf("getting a deleted job returned %v, want %v", err, ErrNotFound)
			}
			list, err = s.ListJobs()
			if err != nil {
				t.Fatalf("list the jobs: %v", err)
			}
			if len(list) != 0 {
				t.Errorf("the store holds %d jobs, want 0", len(list))
			}
		})
	}
}

// checkJob compares the fields of a job.
func checkJob(t *testing.T, got, want *config.JobConfig) {
	t.Helper()
	if got.ID != want.ID {
		t.Errorf("the id of the job is %d, want %d", got.ID, want.ID)
	}
	if got.Name != want.Name {
		t.Errorf("the name of the job is %q, want %q", got.Name, want.Name)
	}
	if got.ReaderDS != want.ReaderDS {
		t.Errorf("the reader data source of the job is %d, want %d", got.ReaderDS, want.ReaderDS)
	}
	if got.WriterDS != want.WriterDS {
		t.Errorf("the writer data source of the job is %d, want %d", got.WriterDS, want.WriterDS)
	}
	if jsonOf(t, got.Reader) != jsonOf(t, want.Reader) {
		t.Errorf("the reader of the job is %s, want %s", jsonOf(t, got.Reader), jsonOf(t, want.Reader))
	}
	if jsonOf(t, got.Writer) != jsonOf(t, want.Writer) {
		t.Errorf("the writer of the job is %s, want %s", jsonOf(t, got.Writer), jsonOf(t, want.Writer))
	}
	if got.Setting != want.Setting {
		t.Errorf("the setting of the job is %v, want %v", got.Setting, want.Setting)
	}
}

func TestJobPluginConfigJSONRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		reader config.PluginConfig
		writer config.PluginConfig
	}{
		{
			name:   "full plugin configuration",
			reader: testPluginConfig("mysqlreader"),
			writer: testPluginConfig("mysqlwriter"),
		},
		{
			name:   "empty parameter",
			reader: config.PluginConfig{Name: "csvreader", Parameter: map[string]any{}},
			writer: config.PluginConfig{Name: "csvwriter", Parameter: map[string]any{}},
		},
		{
			name:   "no parameter",
			reader: config.PluginConfig{Name: "csvreader"},
			writer: config.PluginConfig{Name: "csvwriter"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newTestStore(t)
			job := config.JobConfig{
				Name:     "job",
				ReaderDS: 1,
				WriterDS: 2,
				Reader:   tt.reader,
				Writer:   tt.writer,
				Setting:  testJobSetting(),
			}
			id, err := s.CreateJob(&job)
			if err != nil {
				t.Fatalf("create the job: %v", err)
			}

			// The plugin configuration is stored as JSON text.
			var reader, writer, setting string
			err = s.db.QueryRow(`SELECT reader, writer, setting FROM jobs WHERE id = ?`, id).
				Scan(&reader, &writer, &setting)
			if err != nil {
				t.Fatalf("read the job: %v", err)
			}
			if reader == "" || writer == "" || setting == "" {
				t.Errorf("the job holds the empty json %q %q %q", reader, writer, setting)
			}

			got, err := s.GetJob(id)
			if err != nil {
				t.Fatalf("get the job: %v", err)
			}
			if jsonOf(t, got.Reader) != jsonOf(t, tt.reader) {
				t.Errorf("the reader of the job is %s, want %s",
					jsonOf(t, got.Reader), jsonOf(t, tt.reader))
			}
			if jsonOf(t, got.Writer) != jsonOf(t, tt.writer) {
				t.Errorf("the writer of the job is %s, want %s",
					jsonOf(t, got.Writer), jsonOf(t, tt.writer))
			}
			if got.Setting != testJobSetting() {
				t.Errorf("the setting of the job is %v, want %v", got.Setting, testJobSetting())
			}
		})
	}
}

func TestJobNotFound(t *testing.T) {
	s := newTestStore(t)

	if _, err := s.GetJob(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("getting a missing job returned %v, want %v", err, ErrNotFound)
	}
	if err := s.UpdateJob(&config.JobConfig{ID: 42}); !errors.Is(err, ErrNotFound) {
		t.Errorf("updating a missing job returned %v, want %v", err, ErrNotFound)
	}
	if err := s.DeleteJob(42); !errors.Is(err, ErrNotFound) {
		t.Errorf("deleting a missing job returned %v, want %v", err, ErrNotFound)
	}
}
