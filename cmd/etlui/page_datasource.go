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
	"strconv"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/Breeze0806/go-etl/cmd/etlui/conn"
	"github.com/egoist/mygo/ui"
)

// The state of the data source page.
var (
	dsListState    ui.ListState
	dsListSelected = -1
	dsDeleteDialog bool
	dsTesting      bool
)

// dataSourceTypes returns the types a data source can have.
func dataSourceTypes() []string {
	types := make([]string, 0, len(config.AllDataSourceTypes))
	for _, t := range config.AllDataSourceTypes {
		types = append(types, string(t))
	}
	return types
}

// dataSourcesPage builds the 数据源 page.
func (a *app) dataSourcesPage(c *ui.Context) {
	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			if ui.PrimaryButton(c, "新建").Label("新建数据源").Clicked() {
				a.openDataSourceDialog(-1)
			}
			if ui.Button(c, "编辑").Label("编辑数据源").Disabled(!a.dataSourceSelected()).Clicked() {
				a.openDataSourceDialog(dsListSelected)
			}
			if ui.Button(c, "删除").Label("删除数据源").Disabled(!a.dataSourceSelected()).Clicked() {
				dsDeleteDialog = true
			}
			if ui.Button(c, "测试连接").Label("测试数据源连接").
				Disabled(!a.dataSourceSelected() || dsTesting).Clicked() {
				a.testDataSourceConnection()
			}
		})
		ui.Divider(c)
		a.dataSourceList(c)
	})
	a.dataSourceOverlays(c)
}

// dataSourceList builds the table of the data sources.
func (a *app) dataSourceList(c *ui.Context) {
	theme := c.Theme()
	if len(a.dataSources) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, "还没有数据源，点击「新建」添加第一个。").TextColor(theme.TextMuted)
		})
		return
	}
	cols := []ui.TableColumn{
		{Title: "名称", Width: 200},
		{Title: "类型", Width: 140},
		{Title: "主机", Width: 200},
		{Title: "端口", Width: 90, Align: ui.End},
		{Title: "数据库", Width: 180},
	}
	dsListState.Key = func(i int) any { return a.dataSources[i].ID }
	dsListState.Label = func(i int) string { return a.dataSources[i].Name }
	dsListState.Selected = &dsListSelected
	ui.Table(c, &dsListState, cols, len(a.dataSources), func(row, col int) {
		ds := a.dataSources[row]
		switch col {
		case 0:
			ui.Text(c, ds.Name).SingleLine()
		case 1:
			ui.Text(c, ds.Type.Label())
		case 2:
			ui.Text(c, ds.Host).SingleLine()
		case 3:
			ui.Text(c, config.FormatPort(ds.Port))
		case 4:
			ui.Text(c, ds.Database).SingleLine()
		}
	}).Grow(1).Label("数据源列表")
}

// dataSourceOverlays builds the dialogs of the data source page.
func (a *app) dataSourceOverlays(c *ui.Context) {
	switch ui.AlertDialog(c, &dsDeleteDialog, "删除数据源？",
		"删除后无法恢复，已经用它配置的任务会失效。", "取消", "删除") {
	case 1:
		a.deleteDataSource(c)
	}
	a.dataSourceDialog(c)
}

// dataSourceSelected reports whether a data source of the list is chosen.
func (a *app) dataSourceSelected() bool {
	return dsListSelected >= 0 && dsListSelected < len(a.dataSources)
}

// openDataSourceDialog opens the editor of a data source.
//
// An index below zero opens the editor of a new data source.
func (a *app) openDataSourceDialog(index int) {
	a.dsForm = datasourceForm{Type: string(config.DataSourceMySQL)}
	if index >= 0 && index < len(a.dataSources) {
		ds := a.dataSources[index]
		a.dsForm.ID = ds.ID
		a.dsForm.Name = ds.Name
		a.dsForm.Type = string(ds.Type)
		a.dsForm.Host = ds.Host
		a.dsForm.Port = config.FormatPort(ds.Port)
		a.dsForm.Username = ds.Username
		a.dsForm.Password = ds.Password
		a.dsForm.Database = ds.Database
		a.dsForm.Schema = ds.Schema
		a.dsForm.FilePath = ds.FilePath
	}
	a.dsDialog = true
}

// dataSourceDialog builds the editor of a data source.
func (a *app) dataSourceDialog(c *ui.Context) {
	if !a.dsDialog {
		return
	}
	theme := c.Theme()
	dsType := config.DataSourceType(a.dsForm.Type)
	ui.Modal(c, &a.dsDialog, func() {
		ui.Column(c).Width(560).Height(600).Padding(20).Gap(12).Children(func() {
			ui.Text(c, "数据源").FontSize(16).Bold()
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Field(c, "名称", func() {
					ui.TextInput(c, &a.dsForm.Name).Label("数据源名称")
				}).Error(a.dsForm.Error)
				ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
					ui.Field(c, "类型", func() {
						ui.Select(c, &a.dsForm.Type, dataSourceTypes()).Label("数据源类型")
					})
					ui.Text(c, dsType.Label()).FontSize(12).TextColor(theme.TextMuted)
				})
				if dsType.IsFile() {
					ui.Field(c, "文件路径", func() {
						ui.TextInput(c, &a.dsForm.FilePath).Label("文件路径")
					}).Description("CSV 或 Excel 文件的路径")
				} else {
					ui.Field(c, "主机", func() {
						ui.TextInput(c, &a.dsForm.Host).Label("主机")
					})
					ui.Field(c, "端口", func() {
						ui.TextInput(c, &a.dsForm.Port).Label("端口").
							Placeholder(strconv.Itoa(dsType.DefaultPort()))
					})
					ui.Field(c, "用户名", func() {
						ui.TextInput(c, &a.dsForm.Username).Label("用户名")
					})
					ui.Field(c, "密码", func() {
						ui.TextInput(c, &a.dsForm.Password).Password().Label("密码")
					})
					ui.Field(c, "数据库", func() {
						ui.TextInput(c, &a.dsForm.Database).Label("数据库")
					})
					ui.Field(c, "Schema", func() {
						ui.TextInput(c, &a.dsForm.Schema).Label("Schema")
					})
				}
			})
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "取消").Label("取消编辑数据源").Clicked() {
					a.dsDialog = false
				}
				if ui.PrimaryButton(c, "保存").Label("保存数据源").Clicked() {
					a.saveDataSource(c)
				}
			})
		})
	})
}

// saveDataSource stores the data source of the editor.
func (a *app) saveDataSource(c *ui.Context) {
	if a.dsForm.Name == "" {
		a.dsForm.Error = "名称不能为空"
		return
	}
	port, _ := strconv.Atoi(a.dsForm.Port)
	if port <= 0 {
		port = config.DataSourceType(a.dsForm.Type).DefaultPort()
	}
	ds := &config.DataSource{
		ID:       a.dsForm.ID,
		Name:     a.dsForm.Name,
		Type:     config.DataSourceType(a.dsForm.Type),
		Host:     a.dsForm.Host,
		Port:     port,
		Username: a.dsForm.Username,
		Password: a.dsForm.Password,
		Database: a.dsForm.Database,
		Schema:   a.dsForm.Schema,
		FilePath: a.dsForm.FilePath,
	}
	var err error
	if ds.ID == 0 {
		ds.ID, err = a.store.CreateDataSource(ds)
	} else {
		err = a.store.UpdateDataSource(ds)
	}
	if err != nil {
		a.dsForm.Error = err.Error()
		return
	}
	a.reloadDataSources()
	a.dsDialog = false
	c.Toast("已保存数据源 " + ds.Name)
}

// deleteDataSource deletes the data source the user chose.
func (a *app) deleteDataSource(c *ui.Context) {
	if !a.dataSourceSelected() {
		return
	}
	ds := a.dataSources[dsListSelected]
	if err := a.store.DeleteDataSource(ds.ID); err != nil {
		a.status = err.Error()
		c.Toast("删除失败：" + err.Error())
		return
	}
	a.reloadDataSources()
	dsListSelected = -1
	c.Toast("已删除数据源 " + ds.Name)
}

// testDataSourceConnection pings the data source the user chose.
func (a *app) testDataSourceConnection() {
	if !a.dataSourceSelected() {
		return
	}
	ds := a.dataSources[dsListSelected]
	dsTesting = true
	a.status = "正在测试连接 " + ds.Name + "…"
	go func() {
		err := conn.TestConnection(context.Background(), &ds)
		a.update(func() {
			dsTesting = false
			if err != nil {
				a.status = "连接失败：" + err.Error()
				return
			}
			a.status = "连接成功：" + ds.Name
		})
	}()
}
