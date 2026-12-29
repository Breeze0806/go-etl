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

// The columns of the job table.
const jobColumns = `id, name, reader_ds, writer_ds, reader, writer, setting,` +
	` created_at, updated_at`

// CreateJob stores a new synchronization job and returns its id.
//
// The reader, the writer and the setting of the job are stored as JSON
// text. The created and the updated time of the job are set to the current
// time and written back into the given job.
func (s *Store) CreateJob(j *config.JobConfig) (int64, error) {
	if j == nil {
		return 0, errors.New("store: the job is nil")
	}
	reader, writer, setting, err := encodeJob(j.Reader, j.Writer, j.Setting)
	if err != nil {
		return 0, err
	}

	now := time.Now()
	j.CreatedAt = now
	j.UpdatedAt = now

	res, err := s.db.Exec(`INSERT INTO jobs
		(name, reader_ds, writer_ds, reader, writer, setting, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		j.Name, j.ReaderDS, j.WriterDS, reader, writer, setting,
		toUnix(now), toUnix(now))
	if err != nil {
		return 0, fmt.Errorf("store: create the job %q: %w", j.Name, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: create the job %q: %w", j.Name, err)
	}
	j.ID = id
	return id, nil
}

// UpdateJob updates the synchronization job with the given id.
//
// The updated time of the job is set to the current time and written back
// into the given job.
func (s *Store) UpdateJob(j *config.JobConfig) error {
	if j == nil {
		return errors.New("store: the job is nil")
	}
	if j.ID <= 0 {
		return notFound("job")
	}
	reader, writer, setting, err := encodeJob(j.Reader, j.Writer, j.Setting)
	if err != nil {
		return err
	}
	now := time.Now()
	res, err := s.db.Exec(`UPDATE jobs SET
		name = ?, reader_ds = ?, writer_ds = ?, reader = ?, writer = ?, setting = ?,
		updated_at = ?
		WHERE id = ?`,
		j.Name, j.ReaderDS, j.WriterDS, reader, writer, setting, toUnix(now), j.ID)
	if err != nil {
		return fmt.Errorf("store: update the job %d: %w", j.ID, err)
	}
	if err := checkAffected(res, "job", j.ID); err != nil {
		return err
	}
	j.UpdatedAt = now
	return nil
}

// DeleteJob deletes the synchronization job with the given id.
func (s *Store) DeleteJob(id int64) error {
	res, err := s.db.Exec(`DELETE FROM jobs WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("store: delete the job %d: %w", id, err)
	}
	return checkAffected(res, "job", id)
}

// GetJob returns the synchronization job with the given id.
func (s *Store) GetJob(id int64) (*config.JobConfig, error) {
	row := s.db.QueryRow(`SELECT `+jobColumns+` FROM jobs WHERE id = ?`, id)
	job, err := scanJob(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, notFound("job")
		}
		return nil, err
	}
	return job, nil
}

// ListJobs returns every synchronization job ordered by id.
func (s *Store) ListJobs() ([]config.JobConfig, error) {
	rows, err := s.db.Query(`SELECT ` + jobColumns + ` FROM jobs ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("store: list the jobs: %w", err)
	}
	defer rows.Close()

	list := []config.JobConfig{}
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *job)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: list the jobs: %w", err)
	}
	return list, nil
}

// encodeJob encodes the plugin configurations and the setting of a job.
func encodeJob(reader, writer config.PluginConfig, setting config.JobSetting) (string, string, string, error) {
	readerText, err := encodeJSON(reader)
	if err != nil {
		return "", "", "", fmt.Errorf("store: encode the reader of the job: %w", err)
	}
	writerText, err := encodeJSON(writer)
	if err != nil {
		return "", "", "", fmt.Errorf("store: encode the writer of the job: %w", err)
	}
	settingText, err := encodeJSON(setting)
	if err != nil {
		return "", "", "", fmt.Errorf("store: encode the setting of the job: %w", err)
	}
	return readerText, writerText, settingText, nil
}

// scanJob reads one job row.
func scanJob(row scanner) (*config.JobConfig, error) {
	var (
		job       config.JobConfig
		reader    string
		writer    string
		setting   string
		createdAt int64
		updatedAt int64
	)
	err := row.Scan(&job.ID, &job.Name, &job.ReaderDS, &job.WriterDS, &reader,
		&writer, &setting, &createdAt, &updatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("store: read the job: %w", err)
	}
	if err := decodeJSON(reader, &job.Reader); err != nil {
		return nil, fmt.Errorf("store: decode the reader of the job %q: %w", job.Name, err)
	}
	if err := decodeJSON(writer, &job.Writer); err != nil {
		return nil, fmt.Errorf("store: decode the writer of the job %q: %w", job.Name, err)
	}
	if err := decodeJSON(setting, &job.Setting); err != nil {
		return nil, fmt.Errorf("store: decode the setting of the job %q: %w", job.Name, err)
	}
	job.CreatedAt = fromUnix(createdAt)
	job.UpdatedAt = fromUnix(updatedAt)
	return &job, nil
}
