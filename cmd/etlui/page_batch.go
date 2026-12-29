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
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/Breeze0806/go-etl/cmd/etlui/runner"
	"github.com/egoist/mygo/ui"
)

// The state of the batch page.
//
// The page keeps what is its own outside the app struct, which holds the
// state every page shares.
var (
	// batchListState holds the state of the table of the batches.
	batchListState ui.ListState
	// batchListSelected is the row of the batch list the user chose.
	batchListSelected = -1
	// batchDeleteDialog tells whether the delete confirmation shows.
	batchDeleteDialog bool
	// batchExportPath is where the exported CSV files are written.
	batchExportPath = "~/go-etl-batch.csv"
	// batchImportDialog tells whether the import dialog shows.
	batchImportDialog bool
	// batchImportText is the CSV the user pasted into the import dialog.
	batchImportText string
	// batchImportError is the error of the last import.
	batchImportError string
)

// batchesPage builds the 批量同步 page.
func (a *app) batchesPage(c *ui.Context) {
	theme := c.Theme()
	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			if ui.PrimaryButton(c, "新建").Label("新建批次").Clicked() {
				a.openBatchDialog(-1)
			}
			if ui.Button(c, "编辑").Label("编辑批次").Disabled(!a.batchSelected()).Clicked() {
				a.openBatchDialog(batchListSelected)
			}
			if ui.Button(c, "删除").Label("删除批次").Disabled(!a.batchSelected()).Clicked() {
				batchDeleteDialog = true
			}
			if ui.Button(c, "运行").Label("运行批次").Disabled(!a.batchSelected()).Clicked() {
				a.runBatch(batchListSelected)
			}
			if ui.Button(c, "导入 CSV").Label("导入批次 CSV").Clicked() {
				batchImportDialog = true
				batchImportError = ""
			}
			if ui.Button(c, "导出 CSV").Label("导出批次 CSV").Disabled(!a.batchSelected()).Clicked() {
				a.exportBatchCSV(c, false)
			}
			if ui.Button(c, "导出 CLI 兼容 CSV").Label("导出 CLI 兼容批次 CSV").
				Disabled(!a.batchSelected()).Clicked() {
				a.exportBatchCSV(c, true)
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "导出到").TextColor(theme.TextMuted)
			ui.TextInput(c, &batchExportPath).Label("导出文件路径").Width(320).
				Placeholder("~/go-etl-batch.csv")
		})
		ui.Divider(c)
		a.batchList(c)
	})
	a.batchOverlays(c)
}

// batchList builds the table of the batch configurations.
//
// The columns are the name of the batch, the number of its table pairs and
// the data sources it reads from and writes to.
func (a *app) batchList(c *ui.Context) {
	theme := c.Theme()
	if len(a.batches) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, "还没有批量同步配置，点击「新建」创建第一个。").TextColor(theme.TextMuted)
		})
		return
	}
	cols := []ui.TableColumn{
		{Title: "名称", Width: 240},
		{Title: "表对数", Width: 90, Align: ui.End},
		{Title: "源数据源", Width: 200},
		{Title: "目标数据源", Width: 200},
	}
	batchListState.Key = func(i int) any { return a.batches[i].ID }
	batchListState.Label = func(i int) string { return a.batches[i].Name }
	batchListState.Selected = &batchListSelected
	ui.Table(c, &batchListState, cols, len(a.batches), func(row, col int) {
		batch := a.batches[row]
		switch col {
		case 0:
			ui.Text(c, batch.Name).SingleLine()
		case 1:
			ui.Textf(c, "%d", len(batch.Items))
		case 2:
			ui.Text(c, a.batchDataSourceName(batch.ReaderDS)).SingleLine()
		case 3:
			ui.Text(c, a.batchDataSourceName(batch.WriterDS)).SingleLine()
		}
	}).Grow(1).Label("批量同步配置列表")
}

// batchOverlays builds the dialogs of the batch page.
//
// The edit dialog comes before the import dialog, so that the import
// dialog, when it shows, lies above it.
func (a *app) batchOverlays(c *ui.Context) {
	switch ui.AlertDialog(c, &batchDeleteDialog, "删除批次？",
		"删除后无法恢复。", "取消", "删除") {
	case 1:
		a.deleteBatch(c)
	}
	a.batchEditModal(c)
	a.batchImportModal(c)
}

// batchSelected reports whether a batch of the list is chosen.
func (a *app) batchSelected() bool {
	return batchListSelected >= 0 && batchListSelected < len(a.batches)
}

// batchDataSourceByID returns the data source with the given id.
func (a *app) batchDataSourceByID(id int64) *config.DataSource {
	for i := range a.dataSources {
		if a.dataSources[i].ID == id {
			return &a.dataSources[i]
		}
	}
	return nil
}

// batchDataSourceName returns the name of the data source with the given
// id, or the empty string when there is none.
func (a *app) batchDataSourceName(id int64) string {
	ds := a.batchDataSourceByID(id)
	if ds == nil {
		return ""
	}
	return ds.Name
}

// batchDataSourceType returns the type of the data source with the given
// name, or the empty type when there is none.
func (a *app) batchDataSourceType(name string) config.DataSourceType {
	ds := a.dataSourceByName(name)
	if ds == nil {
		return ""
	}
	return ds.Type
}

// deleteBatch deletes the batch the user chose.
func (a *app) deleteBatch(c *ui.Context) {
	if !a.batchSelected() {
		return
	}
	batch := a.batches[batchListSelected]
	if err := a.store.DeleteBatch(batch.ID); err != nil {
		a.status = err.Error()
		c.Toast("删除批次失败：" + err.Error())
		return
	}
	a.reloadBatches()
	batchListSelected = -1
	c.Toast("已删除批次 " + batch.Name)
}

// exportBatchCSV writes the items of the chosen batch into a CSV file.
//
// The interchange form has a header row and five columns, the legacy form
// has no header row and two columns: the one the go-etl command line tool
// reads with its -w option.
func (a *app) exportBatchCSV(c *ui.Context, legacy bool) {
	if !a.batchSelected() {
		c.Toast("请先选择一个批次")
		return
	}
	batch := a.batches[batchListSelected]
	var (
		data []byte
		err  error
	)
	if legacy {
		data, err = config.ExportBatchLegacyCSV(batch.Items)
	} else {
		data, err = config.ExportBatchCSV(batch.Items)
	}
	if err != nil {
		a.status = err.Error()
		c.Toast("导出失败：" + err.Error())
		return
	}
	path := batchExportFilePath(batchExportPath, legacy)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		a.status = err.Error()
		c.Toast("写入文件失败：" + err.Error())
		return
	}
	a.status = "已导出到 " + path
	c.Toast("已导出到 " + path)
}

// batchExportFilePath returns the path of the exported file.
//
// The legacy form goes into a file of its own, so that it does not
// overwrite the interchange form.
func batchExportFilePath(path string, legacy bool) string {
	path = batchExpandHome(path)
	if !legacy {
		return path
	}
	ext := filepath.Ext(path)
	if ext == "" {
		return path + "-legacy.csv"
	}
	return strings.TrimSuffix(path, ext) + "-legacy" + ext
}

// batchExpandHome replaces the ~ at the start of a path with the home
// directory of the user.
func batchExpandHome(path string) string {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == "~" {
		return home
	}
	return filepath.Join(home, path[2:])
}

// runBatch runs the chosen batch in the background.
//
// The batch runs item after item, and the run is recorded in the history
// of the application, with one record per table pair.
func (a *app) runBatch(index int) {
	if index < 0 || index >= len(a.batches) {
		return
	}
	batch := a.batches[index]
	reader := a.batchDataSourceByID(batch.ReaderDS)
	writer := a.batchDataSourceByID(batch.WriterDS)
	if reader == nil || writer == nil {
		a.status = "批次的数据源已经不存在"
		return
	}
	a.busy = true
	a.status = "批量同步中…"
	go func() {
		items, err := a.runner.RunBatch(context.Background(), &batch, reader, writer, false,
			func(p runner.Progress) {
				a.update(func() {
					a.status = fmt.Sprintf("批量同步中，已处理 %d 行", p.RowsRead)
				})
			})
		runErr := a.recordBatchRun(&batch, items, err)
		a.update(func() {
			a.busy = false
			a.reloadRuns()
			switch {
			case runErr != nil:
				a.status = runErr.Error()
			case err != nil:
				a.status = "批量同步失败：" + err.Error()
			default:
				a.status = fmt.Sprintf("批量同步完成，共 %d 项", len(items))
			}
		})
	}()
}

// recordBatchRun stores the result of a batch run.
//
// The run keeps the state of every table pair, so that the history shows
// which table failed.
func (a *app) recordBatchRun(batch *config.BatchConfig, items []runner.ItemResult,
	runErr error) error {
	run := &config.Run{
		Kind:      config.RunKindBatch,
		RefID:     batch.ID,
		Name:      batch.Name,
		Status:    config.RunCompleted,
		Total:     len(items),
		StartedAt: time.Now(),
	}
	for _, item := range items {
		if item.Status == config.RunCompleted {
			run.Done++
		} else {
			run.Failed++
		}
		run.RowsRead += item.RowsRead
		run.RowsWritten += item.RowsWritten
	}
	if runErr != nil {
		run.Status = config.RunFailed
		run.Error = runErr.Error()
	}
	run.FinishedAt = time.Now()
	runID, err := a.store.CreateRun(run)
	if err != nil {
		return err
	}
	for _, item := range items {
		if _, err := a.store.RecordRunItem(&config.RunItem{
			RunID:       runID,
			Seq:         item.Seq,
			Source:      item.Source,
			Target:      item.Target,
			Status:      item.Status,
			RowsRead:    item.RowsRead,
			RowsWritten: item.RowsWritten,
			Error:       item.Error,
		}); err != nil {
			return err
		}
	}
	return nil
}
