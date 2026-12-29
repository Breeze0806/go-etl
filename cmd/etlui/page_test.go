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

package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/egoist/mygo/ui"
)

// addCSVDataSource puts a csv data source into the store.
func addCSVDataSource(t *testing.T, a *app, name string) *config.DataSource {
	t.Helper()
	ds := &config.DataSource{
		Name:     name,
		Type:     config.DataSourceCSV,
		FilePath: filepath.Join(t.TempDir(), name+".csv"),
	}
	if _, err := a.store.CreateDataSource(ds); err != nil {
		t.Fatal(err)
	}
	a.reloadDataSources()
	return ds
}

func TestDataSourcePageCreatesDataSource(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("新建数据源"); err != nil {
		t.Fatalf("click the new button: %v", err)
	}
	if !tt.HasText("数据源名称") {
		t.Fatalf("the editor did not open, texts: %v", tt.Texts())
	}
	if err := tt.Click("数据源名称"); err != nil {
		t.Fatalf("click the name field: %v", err)
	}
	tt.Type("本地文件")
	if err := tt.Click("保存数据源"); err != nil {
		t.Fatalf("click the save button: %v", err)
	}
	if len(a.dataSources) != 1 {
		t.Fatalf("got %d data sources, want 1", len(a.dataSources))
	}
	if a.dataSources[0].Name != "本地文件" {
		t.Errorf("the name is %q, want 本地文件", a.dataSources[0].Name)
	}
}

func TestBatchPageCreatesBatch(t *testing.T) {
	a := newTestApp(t)
	addCSVDataSource(t, a, "csv1")
	a.router.Push(routeBatches)
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("新建批次"); err != nil {
		t.Fatalf("click the new button: %v", err)
	}
	if !tt.HasText("批次名称") {
		t.Fatalf("the editor did not open, texts: %v", tt.Texts())
	}
	if err := tt.Click("批次名称"); err != nil {
		t.Fatalf("click the name field: %v", err)
	}
	tt.Type("每日全量")
	a.batchForm.ReaderDS = "csv1"
	a.batchForm.WriterDS = "csv1"
	if err := tt.Click("批次项"); err != nil {
		t.Fatalf("click the items tab: %v", err)
	}
	if err := tt.Click("添加批次项"); err != nil {
		t.Fatalf("click the add row button: %v", err)
	}
	if len(a.batchForm.Items) != 1 {
		t.Fatalf("got %d items, want 1", len(a.batchForm.Items))
	}
	if err := tt.Click("第1行源表"); err != nil {
		t.Fatalf("click the source cell: %v", err)
	}
	tt.Type("orders")
	if err := tt.Click("第1行目标表"); err != nil {
		t.Fatalf("click the target cell: %v", err)
	}
	tt.Type("ods_orders")
	if err := tt.Click("保存批次"); err != nil {
		t.Fatalf("click the save button: %v", err)
	}
	if len(a.batches) != 1 {
		t.Fatalf("got %d batches, want 1", len(a.batches))
	}
	if a.batches[0].Name != "每日全量" {
		t.Errorf("the name is %q, want 每日全量", a.batches[0].Name)
	}
	if len(a.batches[0].Items) != 1 {
		t.Fatalf("got %d items, want 1", len(a.batches[0].Items))
	}
	if a.batches[0].Items[0].Source != "orders" || a.batches[0].Items[0].Target != "ods_orders" {
		t.Errorf("the item is %v", a.batches[0].Items[0])
	}
}

func TestBatchPageImportsCSV(t *testing.T) {
	a := newTestApp(t)
	addCSVDataSource(t, a, "csv1")
	a.router.Push(routeBatches)
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("导入 CSV"); err != nil {
		t.Fatalf("click the import button: %v", err)
	}
	if !tt.HasText("CSV 内容") {
		t.Fatalf("the import dialog did not open, texts: %v", tt.Texts())
	}
	if err := tt.Click("CSV 内容"); err != nil {
		t.Fatalf("click the csv field: %v", err)
	}
	tt.Type("source_table,target_table\norders,ods_orders\ncustomers,ods_customers")
	if err := tt.Click("导入"); err != nil {
		t.Fatalf("click the import button: %v", err)
	}
	if len(a.batchForm.Items) != 2 {
		t.Fatalf("got %d items, want 2", len(a.batchForm.Items))
	}
	if a.batchForm.Items[0].Source != "orders" || a.batchForm.Items[1].Target != "ods_customers" {
		t.Errorf("the items are %v", a.batchForm.Items)
	}
}

func TestJobPageCreatesJob(t *testing.T) {
	a := newTestApp(t)
	addCSVDataSource(t, a, "csv1")
	a.router.Push(routeJobs)
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("新建同步任务"); err != nil {
		t.Fatalf("click the new button: %v", err)
	}
	if !tt.HasText("任务名称") {
		t.Fatalf("the editor did not open, texts: %v", tt.Texts())
	}
	if err := tt.Click("任务名称"); err != nil {
		t.Fatalf("click the name field: %v", err)
	}
	tt.Type("导入 csv")
	a.jobForm.ReaderDS = "csv1"
	a.jobForm.WriterDS = "csv1"
	if err := tt.Click("保存任务"); err != nil {
		t.Fatalf("click the save button: %v", err)
	}
	if len(a.jobs) != 1 {
		t.Fatalf("got %d jobs, want 1", len(a.jobs))
	}
	if a.jobs[0].Name != "导入 csv" {
		t.Errorf("the name is %q, want 导入 csv", a.jobs[0].Name)
	}
}

func TestRunPageShowsRuns(t *testing.T) {
	a := newTestApp(t)
	if _, err := a.store.CreateRun(&config.Run{
		Kind:     config.RunKindJob,
		Name:     "第一次同步",
		Status:   config.RunCompleted,
		Total:    1,
		Done:     1,
		RowsRead: 42,
	}); err != nil {
		t.Fatal(err)
	}
	a.reloadRuns()
	a.router.Push(routeRuns)
	tt := ui.NewTester(a.view, 1180, 760)
	if !tt.HasText("第一次同步") {
		t.Errorf("the run is not shown, texts: %v", tt.Texts())
	}
	if !tt.HasText("共 1 次运行") {
		t.Errorf("the summary is not shown, texts: %v", tt.Texts())
	}
}

func TestBatchPageConfigRuns(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.csv")
	if err := os.WriteFile(in, []byte("a,b\n1,2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out.csv")
	a := newTestApp(t)
	ds := addCSVDataSource(t, a, "csv1")
	ds.FilePath = in
	if err := a.store.UpdateDataSource(ds); err != nil {
		t.Fatal(err)
	}
	a.reloadDataSources()
	batch := &config.BatchConfig{
		Name:     "端到端",
		ReaderDS: ds.ID,
		WriterDS: ds.ID,
		Reader: config.PluginConfig{
			Name: "csvreader",
			Parameter: map[string]any{
				"column":   []any{map[string]any{"index": "1", "type": "string"}},
				"encoding": "utf-8",
			},
		},
		Writer: config.PluginConfig{
			Name: "csvwriter",
			Parameter: map[string]any{
				"column":    []any{map[string]any{"index": "1", "type": "string"}},
				"encoding":  "utf-8",
				"hasHeader": true,
			},
		},
		Items: []config.BatchItem{{Source: in, Target: out}},
	}
	if _, err := a.store.CreateBatch(batch); err != nil {
		t.Fatal(err)
	}
	a.reloadBatches()
	results, err := a.runner.RunBatch(context.Background(), &a.batches[0],
		a.dataSourceByID(a.batches[0].ReaderDS), a.dataSourceByID(a.batches[0].WriterDS),
		false, nil)
	if err != nil {
		t.Fatalf("RunBatch: %v", err)
	}
	if len(results) != 1 || results[0].Status != config.RunCompleted {
		t.Fatalf("the results are %v", results)
	}
	if _, err := os.Stat(out); err != nil {
		t.Errorf("the output file is missing: %v", err)
	}
}
