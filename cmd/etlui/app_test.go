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
	"path/filepath"
	"testing"

	"github.com/Breeze0806/go-etl/cmd/etlui/store"
	"github.com/egoist/mygo/ui"
)

func newTestApp(t *testing.T) *app {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "ui.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		st.Close()
	})
	a := newApp(st, "")
	a.reloadDataSources()
	a.reloadJobs()
	a.reloadBatches()
	a.reloadRuns()
	return a
}

func TestViewShowsNavigation(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	for _, text := range []string{"数据源", "同步配置", "批量同步", "运行记录"} {
		if !tt.HasText(text) {
			t.Errorf("the window does not show %q, texts: %v", text, tt.Texts())
		}
	}
}

func TestViewSwitchesPage(t *testing.T) {
	a := newTestApp(t)
	tt := ui.NewTester(a.view, 1180, 760)
	if err := tt.Click("批量同步"); err != nil {
		t.Fatalf("click the batch page: %v", err)
	}
	if !tt.HasText("批量同步") {
		t.Errorf("the batch page is not shown, texts: %v", tt.Texts())
	}
}

func TestViewRendersEveryPage(t *testing.T) {
	a := newTestApp(t)
	titles := map[string]string{
		routeDataSources: "数据源",
		routeJobs:        "同步配置",
		routeBatches:     "批量同步",
		routeRuns:        "运行记录",
	}
	for route, title := range titles {
		a.router.Push(route)
		tt := ui.NewTester(a.view, 1180, 760)
		if len(tt.Texts()) == 0 {
			t.Errorf("the page %q renders nothing", route)
		}
		if !tt.HasText(title) {
			t.Errorf("the page %q does not show %q, texts: %v", route, title, tt.Texts())
		}
	}
}
