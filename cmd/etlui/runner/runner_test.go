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

package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
)

func csvJob(in, out string) *config.JobConfig {
	return &config.JobConfig{
		Name: "csv",
		Reader: config.PluginConfig{
			Name: "csvreader",
			Parameter: map[string]any{
				"path":     []any{in},
				"column":   []any{map[string]any{"index": "1", "type": "string"}},
				"encoding": "utf-8",
			},
		},
		Writer: config.PluginConfig{
			Name: "csvwriter",
			Parameter: map[string]any{
				"path":      []any{out},
				"column":    []any{map[string]any{"index": "1", "type": "string"}},
				"encoding":  "utf-8",
				"hasHeader": true,
			},
		},
	}
}

func writeInput(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	content := "a,b\n1,2\n3,4\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestBuildJobConfig(t *testing.T) {
	job := csvJob("in.csv", "out.csv")
	readerDS := &config.DataSource{
		Type:     config.DataSourceMySQL,
		Host:     "127.0.0.1",
		Port:     3306,
		Username: "root",
		Password: "123456",
		Database: "source",
	}
	writerDS := &config.DataSource{
		Type:     config.DataSourceMySQL,
		Host:     "127.0.0.1",
		Port:     3306,
		Username: "root",
		Password: "123456",
		Database: "destination",
	}
	raw, err := BuildJobConfig(job, readerDS, writerDS)
	if err != nil {
		t.Fatal(err)
	}
	core, _ := raw["core"].(map[string]any)
	container, _ := core["container"].(map[string]any)
	jobConf, _ := container["job"].(map[string]any)
	if id, ok := jobConf["id"].(int); !ok || id < 1 {
		t.Errorf("core.container.job.id = %v, want an integer >= 1", jobConf["id"])
	}
	j, _ := raw["job"].(map[string]any)
	content, _ := j["content"].([]any)
	if len(content) != 1 {
		t.Fatalf("job.content has %d elements, want 1", len(content))
	}
	element, _ := content[0].(map[string]any)
	if _, ok := element["transformer"]; !ok {
		t.Error("job.content.0.transformer is missing")
	}
	reader, _ := element["reader"].(map[string]any)
	if reader["name"] != "csvreader" {
		t.Errorf("reader name = %v, want csvreader", reader["name"])
	}
	param, _ := reader["parameter"].(map[string]any)
	if param["username"] != "root" {
		t.Errorf("reader username = %v, want root", param["username"])
	}
	conn, _ := param["connection"].(map[string]any)
	if conn["url"] != "tcp(127.0.0.1:3306)/source?parseTime=false" {
		t.Errorf("reader url = %v", conn["url"])
	}
	table, _ := conn["table"].(map[string]any)
	if table["db"] != "source" {
		t.Errorf("reader table db = %v, want source", table["db"])
	}
	setting, _ := j["setting"].(map[string]any)
	speed, _ := setting["speed"].(map[string]any)
	for _, key := range []string{"byte", "record", "channel"} {
		if v, ok := speed[key].(int); !ok || v <= 0 {
			t.Errorf("job.setting.speed.%s = %v, want a positive integer", key, speed[key])
		}
	}
}

func TestBuildBatchItemConfig(t *testing.T) {
	batch := &config.BatchConfig{
		Name: "batch",
		Reader: config.PluginConfig{
			Name: "mysqlreader",
			Parameter: map[string]any{
				"column": []any{"*"},
				"where":  "1=1",
			},
		},
		Writer: config.PluginConfig{
			Name: "mysqlwriter",
			Parameter: map[string]any{
				"column":    []any{"*"},
				"writeMode": "insert",
			},
		},
	}
	readerDS := &config.DataSource{Type: config.DataSourceMySQL, Database: "source"}
	writerDS := &config.DataSource{Type: config.DataSourceMySQL, Database: "destination"}
	item := config.BatchItem{
		Source:    "orders",
		Target:    "ods_orders",
		Where:     "id > 10",
		WriteMode: "replace",
		Columns:   []string{"id", "name"},
	}
	raw, err := BuildBatchItemConfig(batch, item, readerDS, writerDS)
	if err != nil {
		t.Fatal(err)
	}
	j, _ := raw["job"].(map[string]any)
	content, _ := j["content"].([]any)
	element, _ := content[0].(map[string]any)
	reader, _ := element["reader"].(map[string]any)
	rparam, _ := reader["parameter"].(map[string]any)
	if rparam["where"] != "id > 10" {
		t.Errorf("reader where = %v, want id > 10", rparam["where"])
	}
	conn, _ := rparam["connection"].(map[string]any)
	table, _ := conn["table"].(map[string]any)
	if table["name"] != "orders" {
		t.Errorf("reader table name = %v, want orders", table["name"])
	}
	columns, _ := rparam["column"].([]any)
	if len(columns) != 2 || columns[0] != "id" {
		t.Errorf("reader column = %v, want [id name]", columns)
	}
	writer, _ := element["writer"].(map[string]any)
	wparam, _ := writer["parameter"].(map[string]any)
	if wparam["writeMode"] != "replace" {
		t.Errorf("writer writeMode = %v, want replace", wparam["writeMode"])
	}
	wconn, _ := wparam["connection"].(map[string]any)
	wtable, _ := wconn["table"].(map[string]any)
	if wtable["name"] != "ods_orders" {
		t.Errorf("writer table name = %v, want ods_orders", wtable["name"])
	}
}

func TestRunJobCSV(t *testing.T) {
	dir := t.TempDir()
	in := writeInput(t, dir, "in.csv")
	out := filepath.Join(dir, "out.csv")
	job := csvJob(in, out)

	r := NewRunner("")
	result, err := r.RunJob(context.Background(), job, nil, nil, nil)
	if err != nil {
		t.Fatalf("RunJob: %v", err)
	}
	if result.Status != config.RunCompleted {
		t.Fatalf("status = %v, error = %v", result.Status, result.Error)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) == 0 {
		t.Error("the output file is empty")
	}
}

func TestRunBatchCSV(t *testing.T) {
	dir := t.TempDir()
	in := writeInput(t, dir, "in.csv")
	out1 := filepath.Join(dir, "out1.csv")
	out2 := filepath.Join(dir, "out2.csv")
	batch := &config.BatchConfig{
		Name: "batch",
		Reader: config.PluginConfig{
			Name: "csvreader",
			Parameter: map[string]any{
				"path":     []any{in},
				"column":   []any{map[string]any{"index": "1", "type": "string"}},
				"encoding": "utf-8",
			},
		},
		Writer: config.PluginConfig{
			Name: "csvwriter",
			Parameter: map[string]any{
				"path":      []any{out1},
				"column":    []any{map[string]any{"index": "1", "type": "string"}},
				"encoding":  "utf-8",
				"hasHeader": true,
			},
		},
		Items: []config.BatchItem{
			{Source: in, Target: out1},
			{Source: in, Target: out2},
		},
	}
	r := NewRunner("")
	results, err := r.RunBatch(context.Background(), batch, nil, nil, false, nil)
	if err != nil {
		t.Fatalf("RunBatch: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("got %d results, want 2", len(results))
	}
	for i, result := range results {
		if result.Status != config.RunCompleted {
			t.Errorf("item %d status = %v, error = %v", i, result.Status, result.Error)
		}
	}
	if _, err = os.Stat(out2); err != nil {
		t.Errorf("the second output file is missing: %v", err)
	}
}
