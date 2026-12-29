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
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/egoist/mygo/ui"
)

// The state of the run page.
var (
	runListState ui.ListState
	runItems     []config.RunItem
	runItemsID   int64
)

// runsPage builds the 运行记录 page.
func (a *app) runsPage(c *ui.Context) {
	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if ui.Button(c, "刷新").Label("刷新运行记录").Clicked() {
				a.reloadRuns()
			}
			ui.Spacer(c)
			a.runSummary(c)
		})
		ui.Divider(c)
		a.runList(c)
		ui.Divider(c)
		a.runDetail(c)
	})
}

// runSummary builds the summary of the runs.
func (a *app) runSummary(c *ui.Context) {
	theme := c.Theme()
	var rows int64
	failed := 0
	for _, run := range a.runs {
		rows += run.RowsRead
		if run.Status == config.RunFailed {
			failed++
		}
	}
	ui.Text(c, fmt.Sprintf("共 %d 次运行 · 失败 %d 次 · 累计 %d 行",
		len(a.runs), failed, rows)).FontSize(12).TextColor(theme.TextMuted)
}

// runList builds the table of the runs.
func (a *app) runList(c *ui.Context) {
	theme := c.Theme()
	if len(a.runs) == 0 {
		ui.Text(c, "还没有运行记录。").TextColor(theme.TextMuted)
		return
	}
	cols := []ui.TableColumn{
		{Title: "名称", Width: 220},
		{Title: "类型", Width: 90},
		{Title: "状态", Width: 90},
		{Title: "行数", Width: 90, Align: ui.End},
		{Title: "开始时间", Width: 160},
		{Title: "耗时", Width: 90, Align: ui.End},
		{Title: "错误", Width: 240},
	}
	runListState.Key = func(i int) any { return a.runs[i].ID }
	runListState.Label = func(i int) string { return a.runs[i].Name }
	runListState.Selected = &a.runSelected
	ui.Table(c, &runListState, cols, len(a.runs), func(row, col int) {
		run := a.runs[row]
		switch col {
		case 0:
			ui.Text(c, run.Name).SingleLine()
		case 1:
			ui.Text(c, runKindLabel(run.Kind))
		case 2:
			ui.Text(c, run.Status.Label())
		case 3:
			ui.Text(c, strconv.FormatInt(run.RowsRead, 10))
		case 4:
			ui.Text(c, runTimeLabel(run.StartedAt))
		case 5:
			ui.Text(c, runDurationLabel(run))
		case 6:
			ui.Text(c, run.Error).SingleLine()
		}
	}).Height(240).Label("运行记录列表")
	if a.runSelected >= 0 && a.runSelected < len(a.runs) {
		run := a.runs[a.runSelected]
		if run.ID != runItemsID {
			runItemsID = run.ID
			runItems, _ = a.store.ListRunItems(run.ID)
		}
	}
}

// runDetail builds the table of the results of the chosen run.
func (a *app) runDetail(c *ui.Context) {
	theme := c.Theme()
	if a.runSelected < 0 || a.runSelected >= len(a.runs) {
		ui.Text(c, "选择一条运行记录查看明细。").FontSize(12).TextColor(theme.TextMuted)
		return
	}
	run := a.runs[a.runSelected]
	if len(runItems) == 0 {
		ui.Text(c, "这次运行没有表对明细。").FontSize(12).TextColor(theme.TextMuted)
	} else {
		cols := []ui.TableColumn{
			{Title: "#", Width: 50, RowHeader: true},
			{Title: "源表", Width: 200},
			{Title: "目标表", Width: 200},
			{Title: "状态", Width: 90},
			{Title: "读行数", Width: 90, Align: ui.End},
			{Title: "写行数", Width: 90, Align: ui.End},
			{Title: "错误", Width: 240},
		}
		ui.Table(c, nil, cols, len(runItems), func(row, col int) {
			item := runItems[row]
			switch col {
			case 0:
				ui.Text(c, strconv.Itoa(item.Seq+1))
			case 1:
				ui.Text(c, item.Source).SingleLine()
			case 2:
				ui.Text(c, item.Target).SingleLine()
			case 3:
				ui.Text(c, item.Status.Label())
			case 4:
				ui.Text(c, strconv.FormatInt(item.RowsRead, 10))
			case 5:
				ui.Text(c, strconv.FormatInt(item.RowsWritten, 10))
			case 6:
				ui.Text(c, item.Error).SingleLine()
			}
		}).Height(200).Label("运行明细")
	}
	a.runLog(c, run)
}

// runLog shows the beginning of the log of a run.
func (a *app) runLog(c *ui.Context, run config.Run) {
	theme := c.Theme()
	if run.LogPath == "" {
		return
	}
	ui.Text(c, "日志："+run.LogPath).FontSize(12).TextColor(theme.TextMuted)
	data, err := os.ReadFile(run.LogPath)
	if err != nil {
		ui.Text(c, "无法读取日志："+err.Error()).FontSize(12).TextColor(theme.Danger)
		return
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > 20 {
		lines = lines[:20]
	}
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		ui.Text(c, line).FontSize(11).TextColor(theme.TextMuted).SingleLine()
	}
}

// runKindLabel returns the name of a kind of run.
func runKindLabel(kind config.RunKind) string {
	switch kind {
	case config.RunKindBatch:
		return "批量"
	case config.RunKindJob:
		return "单次"
	}
	return string(kind)
}

// runTimeLabel renders the start time of a run.
func runTimeLabel(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	return t.Format("2006-01-02 15:04:05")
}

// runDurationLabel renders how long a run took.
func runDurationLabel(run config.Run) string {
	if run.StartedAt.IsZero() || run.FinishedAt.IsZero() {
		return "—"
	}
	duration := run.FinishedAt.Sub(run.StartedAt)
	if duration < time.Second {
		return duration.Round(time.Millisecond).String()
	}
	return duration.Round(time.Second).String()
}
