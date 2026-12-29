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
	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/Breeze0806/go-etl/cmd/etlui/runner"
	"github.com/Breeze0806/go-etl/cmd/etlui/store"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The routes of the application.
const (
	routeDataSources = "/datasources"
	routeJobs        = "/jobs"
	routeBatches     = "/batches"
	routeRuns        = "/runs"
)

// datasourceForm is the editing state of a data source.
type datasourceForm struct {
	ID       int64
	Name     string
	Type     string
	Host     string
	Port     string
	Username string
	Password string
	Database string
	Schema   string
	FilePath string
	Error    string
}

// jobForm is the editing state of a single synchronization job.
type jobForm struct {
	ID          int64
	Name        string
	ReaderDS    string
	WriterDS    string
	ReaderName  string
	WriterName  string
	ReaderParam map[string]any
	WriterParam map[string]any
	ReaderValue *paramValues
	WriterValue *paramValues
	Setting     config.JobSetting
	Error       string
}

// batchForm is the editing state of a batch synchronization configuration.
type batchForm struct {
	ID          int64
	Name        string
	ReaderDS    string
	WriterDS    string
	ReaderName  string
	WriterName  string
	ReaderParam map[string]any
	WriterParam map[string]any
	ReaderValue *paramValues
	WriterValue *paramValues
	Setting     config.JobSetting
	Items       []config.BatchItem
	Error       string
	Message     string
}

// app is the state of the application.
type app struct {
	store  *store.Store
	runner *runner.Runner
	router *ui.Router
	win    *mygo.Window

	dataSources []config.DataSource
	jobs        []config.JobConfig
	batches     []config.BatchConfig
	runs        []config.Run
	runItems    []config.RunItem

	dsForm    datasourceForm
	jobForm   jobForm
	batchForm batchForm

	dsDialog    bool
	jobDialog   bool
	batchDialog bool
	runSelected int

	busy   bool
	status string
}

// newApp creates the application.
func newApp(st *store.Store, logDir string) *app {
	return &app{
		store:  st,
		runner: runner.NewRunner(logDir),
		router: ui.NewRouter(routeDataSources),
		dsForm: datasourceForm{
			Type: string(config.DataSourceMySQL),
		},
		jobForm: jobForm{
			ReaderValue: newParamValues(),
			WriterValue: newParamValues(),
		},
		batchForm: batchForm{
			ReaderValue: newParamValues(),
			WriterValue: newParamValues(),
		},
		runSelected: -1,
	}
}

// view builds the window.
func (a *app) view(c *ui.Context) {
	theme := c.Theme()
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		a.sidebar(c)
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			a.header(c)
			ui.Column(c).Grow(1).MinWidth(0).Padding(16, 20).Children(func() {
				a.router.View(c, func(r *ui.Route) {
					switch {
					case r.Match(routeDataSources):
						r.Title("数据源")
						a.dataSourcesPage(c)
					case r.Match(routeJobs):
						r.Title("同步配置")
						a.jobsPage(c)
					case r.Match(routeBatches):
						r.Title("批量同步")
						a.batchesPage(c)
					case r.Match(routeRuns):
						r.Title("运行记录")
						a.runsPage(c)
					default:
						ui.Text(c, "页面不存在").TextColor(theme.TextMuted)
					}
				})
			})
		})
	})
}

// sidebar builds the navigation.
func (a *app) sidebar(c *ui.Context) {
	theme := c.Theme()
	page := a.router.Path()
	ui.Column(c).Width(220).Shrink(0).PaddingY(12).Background(theme.Surface).Children(func() {
		ui.Text(c, "go-etl").FontSize(18).Bold().Padding(0, 16)
		ui.Text(c, "数据同步工具").FontSize(11).TextColor(theme.TextMuted).Padding(0, 16)
		ui.Sidebar(c, &page, func() {
			ui.SidebarItem(c, routeDataSources, nil, "数据源")
			ui.SidebarItem(c, routeJobs, nil, "同步配置")
			ui.SidebarItem(c, routeBatches, nil, "批量同步")
			ui.SidebarItem(c, routeRuns, nil, "运行记录")
		}).Grow(1).Label("导航").OnChange(func() {
			a.router.Push(page)
		})
		ui.Spacer(c)
	})
}

// header builds the bar on top of the content.
func (a *app) header(c *ui.Context) {
	theme := c.Theme()
	ui.Column(c).Padding(12, 20).Gap(6).Children(func() {
		ui.Row(c).AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Text(c, a.router.Title()).FontSize(20).Bold().Grow(1)
			if a.busy {
				ui.Text(c, "运行中…").TextColor(theme.TextMuted)
			}
		})
		if a.status != "" {
			ui.Text(c, a.status).FontSize(12).TextColor(theme.TextMuted)
		}
	})
}

// reloadDataSources reads the data sources from the store.
func (a *app) reloadDataSources() {
	list, err := a.store.ListDataSources()
	if err != nil {
		a.status = err.Error()
		return
	}
	a.dataSources = list
}

// reloadJobs reads the synchronization jobs from the store.
func (a *app) reloadJobs() {
	list, err := a.store.ListJobs()
	if err != nil {
		a.status = err.Error()
		return
	}
	a.jobs = list
}

// reloadBatches reads the batch configurations from the store.
func (a *app) reloadBatches() {
	list, err := a.store.ListBatches()
	if err != nil {
		a.status = err.Error()
		return
	}
	a.batches = list
}

// reloadRuns reads the run history from the store.
func (a *app) reloadRuns() {
	list, err := a.store.ListRuns(200)
	if err != nil {
		a.status = err.Error()
		return
	}
	a.runs = list
}

// dataSourceNames returns the names of the data sources, the identifier of a
// data source is its name.
func (a *app) dataSourceNames() []string {
	names := make([]string, 0, len(a.dataSources))
	for _, ds := range a.dataSources {
		names = append(names, ds.Name)
	}
	return names
}

// dataSourceByName returns the data source with the given name.
func (a *app) dataSourceByName(name string) *config.DataSource {
	for i := range a.dataSources {
		if a.dataSources[i].Name == name {
			return &a.dataSources[i]
		}
	}
	return nil
}

// update changes the state of the application on the main thread.
//
// The window is missing when the application did not open its window yet,
// as in the tests, then the state changes right away.
func (a *app) update(fn func()) {
	if a.win == nil {
		fn()
		return
	}
	a.win.Update(fn)
}

// dataSourceNameByID returns the name of the data source with the given id.
func (a *app) dataSourceNameByID(id int64) string {
	for i := range a.dataSources {
		if a.dataSources[i].ID == id {
			return a.dataSources[i].Name
		}
	}
	return ""
}
