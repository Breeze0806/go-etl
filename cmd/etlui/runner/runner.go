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

// Package runner executes the synchronization configurations of the desktop
// user interface with the go-etl engine.
package runner

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	etlconfig "github.com/Breeze0806/go-etl/config"
	"github.com/Breeze0806/go-etl/datax/core/job"
	"github.com/Breeze0806/go-etl/datax/core/statistics/container"
	etllog "github.com/Breeze0806/go/log"
)

// Progress is the progress of a running job.
type Progress struct {
	RowsRead    int64
	RowsWritten int64
	Phase       string
}

// Result is the outcome of one executed job.
type Result struct {
	Status      config.RunStatus
	RowsRead    int64
	RowsWritten int64
	Error       string
	StartedAt   time.Time
	FinishedAt  time.Time
	LogPath     string
}

// ItemResult is the outcome of one table pair of a batch.
type ItemResult struct {
	Seq         int
	Source      string
	Target      string
	Status      config.RunStatus
	RowsRead    int64
	RowsWritten int64
	Error       string
}

// BuildJobConfig builds the go-etl job configuration of a single job.
//
// The reader and writer parameters come from the job, the connection
// information comes from the data sources.
func BuildJobConfig(job *config.JobConfig, readerDS, writerDS *config.DataSource) (map[string]any, error) {
	if job == nil {
		return nil, errors.New("job is nil")
	}
	if job.Reader.Name == "" {
		return nil, errors.New("job has no reader plugin")
	}
	if job.Writer.Name == "" {
		return nil, errors.New("job has no writer plugin")
	}
	readerParam := config.MergeConnection(job.Reader.Parameter, readerDS, "reader")
	writerParam := config.MergeConnection(job.Writer.Parameter, writerDS, "writer")
	return newJobConfig(job.Reader.Name, readerParam, job.Writer.Name, writerParam, job.Setting), nil
}

// BuildBatchItemConfig builds the go-etl job configuration of one item of a
// batch.
//
// The source of the item is the table that is read, the target is the table
// that is written. The write mode, the where condition and the column list
// of the item override the ones of the batch.
func BuildBatchItemConfig(batch *config.BatchConfig, item config.BatchItem, readerDS, writerDS *config.DataSource) (map[string]any, error) {
	if batch == nil {
		return nil, errors.New("batch is nil")
	}
	if batch.Reader.Name == "" {
		return nil, errors.New("batch has no reader plugin")
	}
	if batch.Writer.Name == "" {
		return nil, errors.New("batch has no writer plugin")
	}
	readerParam := config.MergeConnection(batch.Reader.Parameter, readerDS, "reader")
	writerParam := config.MergeConnection(batch.Writer.Parameter, writerDS, "writer")

	if item.Source != "" {
		applyTable(readerParam, batch.Reader.Name, item.Source)
	}
	if item.Target != "" {
		applyTable(writerParam, batch.Writer.Name, item.Target)
	}
	if item.Where != "" {
		config.SetParam(readerParam, "where", item.Where)
	}
	if item.WriteMode != "" {
		config.SetParam(writerParam, "writeMode", item.WriteMode)
	}
	if len(item.Columns) > 0 {
		config.SetStringList(readerParam, "column", item.Columns)
		config.SetStringList(writerParam, "column", item.Columns)
	}
	return newJobConfig(batch.Reader.Name, readerParam, batch.Writer.Name, writerParam, batch.Setting), nil
}

// applyTable writes the table name or the file path of a plugin parameter.
//
// The file plugins read and write a file instead of a table.
func applyTable(param map[string]any, pluginName string, name string) {
	switch pluginName {
	case "csvreader", "csvwriter":
		config.SetParam(param, "path", []any{name})
	case "xlsxreader", "xlsxwriter":
		sheets := []any{}
		if v, ok := config.GetParam(param, "xlsxs.0.sheets"); ok {
			if list, ok := v.([]any); ok {
				sheets = list
			}
		}
		config.SetParam(param, "xlsxs", []any{map[string]any{
			"path":   name,
			"sheets": sheets,
		}})
	default:
		config.SetParam(param, "connection.table.name", name)
	}
}

// newJobConfig assembles the job configuration the go-etl engine expects.
func newJobConfig(readerName string, readerParam map[string]any, writerName string,
	writerParam map[string]any, setting config.JobSetting) map[string]any {
	s := setting.WithDefaults()
	return map[string]any{
		"core": map[string]any{
			"container": map[string]any{
				"job": map[string]any{
					"id":            1,
					"sleepInterval": 100,
				},
			},
		},
		"job": map[string]any{
			"content": []any{
				map[string]any{
					"reader": map[string]any{
						"name":      readerName,
						"parameter": readerParam,
					},
					"writer": map[string]any{
						"name":      writerName,
						"parameter": writerParam,
					},
					"transformer": []any{},
				},
			},
			"setting": map[string]any{
				"speed": map[string]any{
					"byte":    s.BytePerSecond,
					"record":  s.RecordPerSecond,
					"channel": s.ChannelCount,
				},
				"errorLimit": map[string]any{
					"record":     s.ErrorLimitRecord,
					"percentage": s.ErrorLimitPercent,
				},
			},
		},
	}
}

// Runner executes jobs.
//
// A runner runs one job at a time, because the go-etl engine logs to the
// process wide logger.
type Runner struct {
	logDir string
	mu     sync.Mutex
}

// NewRunner creates a runner. The logs of the runs are written to logDir,
// an empty logDir disables the log files.
func NewRunner(logDir string) *Runner {
	return &Runner{logDir: logDir}
}

// RunJob executes a single job.
//
// onProgress may be nil. It is called from another goroutine while the job
// runs, so it must not block for long.
func (r *Runner) RunJob(ctx context.Context, job *config.JobConfig, readerDS,
	writerDS *config.DataSource, onProgress func(Progress)) (Result, error) {
	raw, err := BuildJobConfig(job, readerDS, writerDS)
	if err != nil {
		return Result{
			Status:     config.RunFailed,
			Error:      err.Error(),
			StartedAt:  time.Now(),
			FinishedAt: time.Now(),
		}, err
	}
	return r.run(ctx, raw, onProgress)
}

// RunBatch executes every item of a batch in order.
//
// It stops at the first failing item unless continueOnError is true.
func (r *Runner) RunBatch(ctx context.Context, batch *config.BatchConfig, readerDS,
	writerDS *config.DataSource, continueOnError bool, onProgress func(Progress)) ([]ItemResult, error) {
	if batch == nil {
		return nil, errors.New("batch is nil")
	}
	results := make([]ItemResult, 0, len(batch.Items))
	for i, item := range batch.Items {
		if err := ctx.Err(); err != nil {
			results = append(results, ItemResult{
				Seq:    i,
				Source: item.Source,
				Target: item.Target,
				Status: config.RunCancelled,
				Error:  err.Error(),
			})
			return results, err
		}
		raw, err := BuildBatchItemConfig(batch, item, readerDS, writerDS)
		if err != nil {
			results = append(results, ItemResult{
				Seq:    i,
				Source: item.Source,
				Target: item.Target,
				Status: config.RunFailed,
				Error:  err.Error(),
			})
			if !continueOnError {
				return results, err
			}
			continue
		}
		res, err := r.run(ctx, raw, onProgress)
		result := ItemResult{
			Seq:         i,
			Source:      item.Source,
			Target:      item.Target,
			Status:      res.Status,
			RowsRead:    res.RowsRead,
			RowsWritten: res.RowsWritten,
			Error:       res.Error,
		}
		results = append(results, result)
		if err != nil && !continueOnError {
			return results, err
		}
	}
	return results, nil
}

// run executes one job configuration.
func (r *Runner) run(ctx context.Context, raw map[string]any, onProgress func(Progress)) (Result, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	result := Result{
		Status:    config.RunRunning,
		StartedAt: time.Now(),
	}
	data, err := json.Marshal(raw)
	if err != nil {
		result.Status = config.RunFailed
		result.Error = err.Error()
		result.FinishedAt = time.Now()
		return result, err
	}
	conf, err := etlconfig.NewJSONFromBytes(data)
	if err != nil {
		result.Status = config.RunFailed
		result.Error = err.Error()
		result.FinishedAt = time.Now()
		return result, err
	}
	container, err := job.NewContainer(ctx, conf)
	if err != nil {
		result.Status = config.RunFailed
		result.Error = err.Error()
		result.FinishedAt = time.Now()
		return result, err
	}

	restore, logPath := r.captureLog()
	defer restore()

	stop := make(chan struct{})
	var wg sync.WaitGroup
	if onProgress != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ticker := time.NewTicker(300 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-stop:
					return
				case <-ctx.Done():
					return
				case <-ticker.C:
					onProgress(readProgress(container.Metrics()))
				}
			}
		}()
	}

	err = container.Start()
	close(stop)
	wg.Wait()

	result.FinishedAt = time.Now()
	result.LogPath = logPath
	result.RowsRead = readRows(container.Metrics())
	result.RowsWritten = result.RowsRead
	if err != nil {
		result.Status = config.RunFailed
		result.Error = err.Error()
		if ctx.Err() != nil {
			result.Status = config.RunCancelled
		}
		return result, err
	}
	result.Status = config.RunCompleted
	return result, nil
}

// captureLog redirects the process logger into a log file while a job runs
// and returns the function that restores it.
func (r *Runner) captureLog() (func(), string) {
	if r.logDir == "" {
		return func() {}, ""
	}
	if err := os.MkdirAll(r.logDir, 0o755); err != nil {
		return func() {}, ""
	}
	name := fmt.Sprintf("run-%d.log", time.Now().UnixNano())
	path := filepath.Join(r.logDir, name)
	file, err := os.Create(path)
	if err != nil {
		return func() {}, ""
	}
	previous := etllog.GetLogger()
	writer := io.MultiWriter(os.Stderr, file)
	etllog.SetLogger(etllog.NewDefaultLogger(writer, etllog.InfoLevel, "[go-etl]"))
	return func() {
		etllog.SetLogger(previous)
		file.Close()
	}, path
}

// readProgress reads the progress of a running job from its metrics.
func readProgress(metrics *container.Metrics) Progress {
	progress := Progress{}
	if metrics == nil {
		return progress
	}
	progress.RowsRead = readRows(metrics)
	progress.RowsWritten = progress.RowsRead
	return progress
}

// readRows sums the records of every task of a job.
func readRows(metrics *container.Metrics) int64 {
	if metrics == nil {
		return 0
	}
	j := metrics.JSON()
	if j == nil {
		return 0
	}
	groups, err := j.GetMap("metrics")
	if err != nil {
		return 0
	}
	var rows int64
	for _, group := range groups {
		tasks, err := group.GetMap("metrics")
		if err != nil {
			continue
		}
		for _, task := range tasks {
			count, err := task.GetInt64("channel.totalRecord")
			if err != nil {
				continue
			}
			rows += count
		}
	}
	return rows
}
