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
	"strconv"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/egoist/mygo/ui"
)

// The state of the table of the items of a batch.
var (
	batchItemsState    ui.ListState
	batchItemsSelected = -1
	batchItemColumns   []string
	batchDialogTab     int
)

// openBatchDialog opens the editor of a batch.
//
// An index below zero opens the editor of a new batch.
func (a *app) openBatchDialog(index int) {
	a.batchForm = batchForm{
		ReaderValue: newParamValues(),
		WriterValue: newParamValues(),
	}
	batchItemsSelected = -1
	batchItemColumns = nil
	if index >= 0 && index < len(a.batches) {
		batch := a.batches[index]
		a.batchForm.ID = batch.ID
		a.batchForm.Name = batch.Name
		a.batchForm.ReaderName = batch.Reader.Name
		a.batchForm.WriterName = batch.Writer.Name
		a.batchForm.ReaderParam = config.CloneParam(batch.Reader.Parameter)
		a.batchForm.WriterParam = config.CloneParam(batch.Writer.Parameter)
		a.batchForm.Setting = batch.Setting
		a.batchForm.Items = append([]config.BatchItem(nil), batch.Items...)
		a.batchForm.ReaderDS = a.dataSourceNameByID(batch.ReaderDS)
		a.batchForm.WriterDS = a.dataSourceNameByID(batch.WriterDS)
	}
	a.batchDialog = true
}

// batchEditModal builds the editor of a batch.
func (a *app) batchEditModal(c *ui.Context) {
	if !a.batchDialog {
		return
	}
	theme := c.Theme()
	ui.Modal(c, &a.batchDialog, func() {
		ui.Column(c).Width(880).MaxWidth(880).Height(620).Padding(20).Gap(12).Children(func() {
			ui.Text(c, "批量同步配置").FontSize(16).Bold()
			ui.Tabs(c, &batchDialogTab, "基本", "源端参数", "目标端参数", "批次项").
				Label("批次编辑分区")
			switch batchDialogTab {
			case 0:
				a.batchBasicTab(c)
			case 1:
				a.batchReaderTab(c)
			case 2:
				a.batchWriterTab(c)
			default:
				a.batchItemsTab(c)
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				if a.batchForm.Message != "" {
					ui.Text(c, a.batchForm.Message).FontSize(12).TextColor(theme.TextMuted)
				}
				ui.Spacer(c)
				if ui.Button(c, "取消").Label("取消编辑批次").Clicked() {
					a.batchDialog = false
				}
				if ui.PrimaryButton(c, "保存").Label("保存批次").Clicked() {
					a.saveBatch(c)
				}
			})
		})
	})
}

// batchBasicTab builds the tab with the name and the data sources of a
// batch.
func (a *app) batchBasicTab(c *ui.Context) {
	ui.Field(c, "批次名称", func() {
		ui.TextInput(c, &a.batchForm.Name).Label("批次名称")
	}).Error(a.batchForm.Error)
	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "源数据源", func() {
			ui.Select(c, &a.batchForm.ReaderDS, a.dataSourceNames()).Label("源数据源")
		})
		ui.Field(c, "目标数据源", func() {
			ui.Select(c, &a.batchForm.WriterDS, a.dataSourceNames()).Label("目标数据源")
		})
	})
}

// batchReaderTab builds the tab with the parameters of the reader.
func (a *app) batchReaderTab(c *ui.Context) {
	readerType := a.batchDataSourceType(a.batchForm.ReaderDS)
	if readerType == "" {
		ui.Text(c, "请先在「基本」里选择源数据源。").TextColor(c.Theme().TextMuted)
		return
	}
	name, param, ok := pluginFor(readerType, "reader")
	if ok && a.batchForm.ReaderName != name {
		a.batchForm.ReaderName = name
		a.batchForm.ReaderParam = param
	}
	schema, found := config.ReaderSchema(readerType)
	if !found {
		return
	}
	ui.Scroll(c).Grow(1).Children(func() {
		paramEditor(c, schema, a.batchForm.ReaderParam, a.batchForm.ReaderValue)
	})
}

// batchWriterTab builds the tab with the parameters of the writer.
func (a *app) batchWriterTab(c *ui.Context) {
	writerType := a.batchDataSourceType(a.batchForm.WriterDS)
	if writerType == "" {
		ui.Text(c, "请先在「基本」里选择目标数据源。").TextColor(c.Theme().TextMuted)
		return
	}
	name, param, ok := pluginFor(writerType, "writer")
	if ok && a.batchForm.WriterName != name {
		a.batchForm.WriterName = name
		a.batchForm.WriterParam = param
	}
	schema, found := config.WriterSchema(writerType)
	if !found {
		return
	}
	ui.Scroll(c).Grow(1).Children(func() {
		paramEditor(c, schema, a.batchForm.WriterParam, a.batchForm.WriterValue)
	})
}

// batchItemsTab builds the tab with the table pairs of a batch.
func (a *app) batchItemsTab(c *ui.Context) {
	a.batchItemsGrid(c)
	ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
		if ui.Button(c, "添加一行").Label("添加批次项").Clicked() {
			a.batchForm.Items = append(a.batchForm.Items, config.BatchItem{})
			batchItemColumns = append(batchItemColumns, "")
		}
		if ui.Button(c, "删除选中行").Label("删除批次项").
			Disabled(batchItemsSelected < 0 || batchItemsSelected >= len(a.batchForm.Items)).
			Clicked() {
			a.batchRemoveItem(batchItemsSelected)
		}
	})
}

// batchItemsGrid builds the table of the table pairs of a batch.
//
// Every cell of the first four columns is edited in place.
func (a *app) batchItemsGrid(c *ui.Context) {
	theme := c.Theme()
	ui.Text(c, "批次项（源表 → 目标表）").FontSize(13).Bold()
	if len(a.batchForm.Items) == 0 {
		ui.Text(c, "还没有批次项，点击「添加一行」或用「导入 CSV」批量添加。").FontSize(12).
			TextColor(theme.TextMuted)
		return
	}
	batchSyncColumns(a.batchForm.Items)
	cols := []ui.TableColumn{
		{Title: "源表", Width: 160},
		{Title: "目标表", Width: 160},
		{Title: "写入模式", Width: 110},
		{Title: "过滤条件", Width: 170},
		{Title: "列清单", Width: 170},
	}
	batchItemsState.Key = func(i int) any { return i }
	batchItemsState.Selected = &batchItemsSelected
	ui.Table(c, &batchItemsState, cols, len(a.batchForm.Items), func(row, col int) {
		item := &a.batchForm.Items[row]
		switch col {
		case 0:
			ui.TextInput(c, &item.Source).Label(batchCellLabel(row, "源表"))
		case 1:
			ui.TextInput(c, &item.Target).Label(batchCellLabel(row, "目标表"))
		case 2:
			ui.TextInput(c, &item.WriteMode).Label(batchCellLabel(row, "写入模式"))
		case 3:
			ui.TextInput(c, &item.Where).Label(batchCellLabel(row, "过滤条件"))
		case 4:
			ui.TextInput(c, &batchItemColumns[row]).Label(batchCellLabel(row, "列清单"))
		}
	}).Height(240).Label("批次项列表")
}

// batchCellLabel names the cell of a row, so that every cell of the grid has
// its own name.
func batchCellLabel(row int, name string) string {
	return "第" + strconv.Itoa(row+1) + "行" + name
}

// batchSyncColumns keeps the column list texts as long as the items are.
func batchSyncColumns(items []config.BatchItem) {
	for len(batchItemColumns) < len(items) {
		batchItemColumns = append(batchItemColumns, "")
	}
	if len(batchItemColumns) > len(items) {
		batchItemColumns = batchItemColumns[:len(items)]
	}
	for i := range items {
		if batchItemColumns[i] == "" && len(items[i].Columns) > 0 {
			batchItemColumns[i] = config.FormatColumnList(items[i].Columns)
		}
	}
}

// batchRemoveItem removes the item at the given index.
func (a *app) batchRemoveItem(index int) {
	if index < 0 || index >= len(a.batchForm.Items) {
		return
	}
	a.batchForm.Items = append(a.batchForm.Items[:index], a.batchForm.Items[index+1:]...)
	if index < len(batchItemColumns) {
		batchItemColumns = append(batchItemColumns[:index], batchItemColumns[index+1:]...)
	}
	batchItemsSelected = -1
}

// saveBatch stores the batch of the editor.
func (a *app) saveBatch(c *ui.Context) {
	if a.batchForm.Name == "" {
		a.batchForm.Error = "批次名称不能为空"
		return
	}
	reader := a.dataSourceByName(a.batchForm.ReaderDS)
	writer := a.dataSourceByName(a.batchForm.WriterDS)
	if reader == nil || writer == nil {
		a.batchForm.Error = "请选择源数据源和目标数据源"
		return
	}
	items := make([]config.BatchItem, 0, len(a.batchForm.Items))
	for i, item := range a.batchForm.Items {
		if item.Source == "" && item.Target == "" {
			continue
		}
		if i < len(batchItemColumns) {
			item.Columns = config.ParseColumnList(batchItemColumns[i])
		}
		items = append(items, item)
	}
	batch := &config.BatchConfig{
		ID:       a.batchForm.ID,
		Name:     a.batchForm.Name,
		ReaderDS: reader.ID,
		WriterDS: writer.ID,
		Reader:   config.PluginConfig{Name: a.batchForm.ReaderName, Parameter: a.batchForm.ReaderParam},
		Writer:   config.PluginConfig{Name: a.batchForm.WriterName, Parameter: a.batchForm.WriterParam},
		Setting:  a.batchForm.Setting,
		Items:    items,
	}
	var err error
	if batch.ID == 0 {
		batch.ID, err = a.store.CreateBatch(batch)
	} else {
		err = a.store.UpdateBatch(batch)
	}
	if err != nil {
		a.batchForm.Error = err.Error()
		return
	}
	a.reloadBatches()
	a.batchDialog = false
	c.Toast("已保存批次 " + batch.Name)
}

// batchImportModal builds the dialog that imports a CSV of table pairs.
func (a *app) batchImportModal(c *ui.Context) {
	if !batchImportDialog {
		return
	}
	theme := c.Theme()
	ui.Modal(c, &batchImportDialog, func() {
		ui.Column(c).Width(720).Padding(20).Gap(12).Children(func() {
			ui.Text(c, "导入批次 CSV").FontSize(16).Bold()
			ui.Text(c, "第一行可以是表头 source_table,target_table,write_mode,where,columns；"+
				"也可以是 go-etl 的两列格式 source,target。").FontSize(12).TextColor(theme.TextMuted)
			ui.TextArea(c, &batchImportText).Label("CSV 内容").Height(220).
				Placeholder("source_table,target_table,write_mode,where,columns")
			if batchImportError != "" {
				ui.Text(c, batchImportError).FontSize(12).TextColor(theme.Danger)
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "取消").Label("取消导入").Clicked() {
					batchImportDialog = false
				}
				if ui.PrimaryButton(c, "导入").Label("导入批次").Clicked() {
					a.importBatchCSV(c)
				}
			})
		})
	})
}

// importBatchCSV parses the pasted CSV and puts its rows into the editor.
func (a *app) importBatchCSV(c *ui.Context) {
	items, err := config.ImportBatchCSV([]byte(batchImportText))
	if err != nil {
		batchImportError = err.Error()
		return
	}
	a.batchForm.Items = items
	batchItemColumns = nil
	batchSyncColumns(items)
	batchImportDialog = false
	a.batchForm.Message = "已导入 " + strconv.Itoa(len(items)) + " 个批次项"
	c.Toast(a.batchForm.Message)
}
