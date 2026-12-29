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
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/egoist/mygo/ui"
)

// TestScreenshot renders every page and writes a PNG of it.
//
// It only runs when ETLUI_SHOT_DIR names a directory.
func TestScreenshot(t *testing.T) {
	dir := os.Getenv("ETLUI_SHOT_DIR")
	if dir == "" {
		t.Skip("ETLUI_SHOT_DIR is not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t)
	pages := []struct {
		name  string
		route string
	}{
		{"datasources", routeDataSources},
		{"jobs", routeJobs},
		{"batches", routeBatches},
		{"runs", routeRuns},
	}
	for _, page := range pages {
		a.router.Push(page.route)
		tt := ui.NewTester(a.view, 1180, 760)
		tt.Advance(time.Second)
		tt.Frame()
		shot(t, dir, page.name, tt)
	}
	a.shotDialogs(t, dir)
}

// shotDialogs writes a PNG of the dialogs of the application.
func (a *app) shotDialogs(t *testing.T, dir string) {
	ds := &config.DataSource{
		Name:     "生产库",
		Type:     config.DataSourceMySQL,
		Host:     "10.0.0.1",
		Port:     3306,
		Username: "etl",
		Database: "shop",
	}
	if _, err := a.store.CreateDataSource(ds); err != nil {
		t.Fatal(err)
	}
	a.reloadDataSources()

	a.router.Push(routeDataSources)
	tt := ui.NewTester(a.view, 1180, 760)
	tt.Advance(time.Second)
	if err := tt.Click("新建数据源"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	shot(t, dir, "datasource-dialog", tt)

	a.router.Push(routeBatches)
	tt = ui.NewTester(a.view, 1180, 760)
	tt.Advance(time.Second)
	if err := tt.Click("新建批次"); err != nil {
		t.Fatal(err)
	}
	a.batchForm.ReaderDS = ds.Name
	a.batchForm.WriterDS = ds.Name
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("源端参数"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	shot(t, dir, "batch-params", tt)

	a.batchDialog = false
	tt = ui.NewTester(a.view, 1180, 760)
	tt.Advance(time.Second)
	if err := tt.Click("新建批次"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("批次项"); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := tt.Click("添加批次项"); err != nil {
			t.Fatal(err)
		}
	}
	tt.Advance(time.Second)
	tt.Frame()
	shot(t, dir, "batch-items", tt)
}

// shot writes the last frame of the tester into a PNG file.
func shot(t *testing.T, dir string, name string, tt *ui.Tester) {
	t.Helper()
	image := tt.Image()
	if image == nil {
		t.Fatalf("the view %q rendered no image", name)
	}
	file, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(file, image); err != nil {
		file.Close()
		t.Fatal(err)
	}
	file.Close()
}
