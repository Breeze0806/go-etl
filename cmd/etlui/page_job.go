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
	"strconv"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/Breeze0806/go-etl/cmd/etlui/runner"
	"github.com/egoist/mygo/ui"
)

// The state of the job page.
var (
	jobListState    ui.ListState
	jobListSelected = -1
	jobDeleteDialog bool
	jobDialogTab    int
)

// jobsPage builds the 同步配置 page.
func (a *app) jobsPage(c *ui.Context) {
	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			if ui.PrimaryButton(c, "新建").Label("新建同步任务").Clicked() {
				a.openJobDialog(-1)
			}
			if ui.Button(c, "编辑").Label("编辑同步任务").Disabled(!a.jobSelected()).Clicked() {
				a.openJobDialog(jobListSelected)
			}
			if ui.Button(c, "删除").Label("删除同步任务").Disabled(!a.jobSelected()).Clicked() {
				jobDeleteDialog = true
			}
			if ui.Button(c, "运行").Label("运行同步任务").
				Disabled(!a.jobSelected() || a.busy).Clicked() {
				a.runJob(jobListSelected)
			}
		})
		ui.Divider(c)
		a.jobList(c)
	})
	a.jobOverlays(c)
}

// jobList builds the table of the synchronization jobs.
func (a *app) jobList(c *ui.Context) {
	theme := c.Theme()
	if len(a.jobs) == 0 {
		ui.Column(c).Grow(1).Center().Children(func() {
			ui.Text(c, "还没有同步任务，点击「新建」创建第一个。").TextColor(theme.TextMuted)
		})
		return
	}
	cols := []ui.TableColumn{
		{Title: "名称", Width: 240},
		{Title: "源数据源", Width: 200},
		{Title: "目标数据源", Width: 200},
		{Title: "插件", Width: 260},
	}
	jobListState.Key = func(i int) any { return a.jobs[i].ID }
	jobListState.Label = func(i int) string { return a.jobs[i].Name }
	jobListState.Selected = &jobListSelected
	ui.Table(c, &jobListState, cols, len(a.jobs), func(row, col int) {
		job := a.jobs[row]
		switch col {
		case 0:
			ui.Text(c, job.Name).SingleLine()
		case 1:
			ui.Text(c, a.dataSourceNameByID(job.ReaderDS)).SingleLine()
		case 2:
			ui.Text(c, a.dataSourceNameByID(job.WriterDS)).SingleLine()
		case 3:
			ui.Text(c, job.Reader.Name+" → "+job.Writer.Name).SingleLine()
		}
	}).Grow(1).Label("同步任务列表")
}

// jobOverlays builds the dialogs of the job page.
func (a *app) jobOverlays(c *ui.Context) {
	switch ui.AlertDialog(c, &jobDeleteDialog, "删除同步任务？",
		"删除后无法恢复。", "取消", "删除") {
	case 1:
		a.deleteJob(c)
	}
	a.jobEditor(c)
}

// jobSelected reports whether a job of the list is chosen.
func (a *app) jobSelected() bool {
	return jobListSelected >= 0 && jobListSelected < len(a.jobs)
}

// openJobDialog opens the editor of a synchronization job.
//
// An index below zero opens the editor of a new job.
func (a *app) openJobDialog(index int) {
	a.jobForm = jobForm{
		ReaderValue: newParamValues(),
		WriterValue: newParamValues(),
		Setting:     config.JobSetting{}.WithDefaults(),
	}
	if index >= 0 && index < len(a.jobs) {
		job := a.jobs[index]
		a.jobForm.ID = job.ID
		a.jobForm.Name = job.Name
		a.jobForm.ReaderName = job.Reader.Name
		a.jobForm.WriterName = job.Writer.Name
		a.jobForm.ReaderParam = config.CloneParam(job.Reader.Parameter)
		a.jobForm.WriterParam = config.CloneParam(job.Writer.Parameter)
		a.jobForm.Setting = job.Setting
		a.jobForm.ReaderDS = a.dataSourceNameByID(job.ReaderDS)
		a.jobForm.WriterDS = a.dataSourceNameByID(job.WriterDS)
	}
	a.jobDialog = true
}

// jobDialog builds the editor of a synchronization job.
func (a *app) jobEditor(c *ui.Context) {
	if !a.jobDialog {
		return
	}
	ui.Modal(c, &a.jobDialog, func() {
		ui.Column(c).Width(880).MaxWidth(880).Height(620).Padding(20).Gap(12).Children(func() {
			ui.Text(c, "同步任务").FontSize(16).Bold()
			ui.Tabs(c, &jobDialogTab, "基本", "源端参数", "目标端参数", "速度").
				Label("任务编辑分区")
			switch jobDialogTab {
			case 0:
				a.jobBasicTab(c)
			case 1:
				a.jobReaderTab(c)
			case 2:
				a.jobWriterTab(c)
			default:
				a.jobSpeedForm(c)
			}
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Spacer(c)
				if ui.Button(c, "取消").Label("取消编辑任务").Clicked() {
					a.jobDialog = false
				}
				if ui.PrimaryButton(c, "保存").Label("保存任务").Clicked() {
					a.saveJob(c)
				}
			})
		})
	})
}

// jobBasicTab builds the tab with the name and the data sources of a job.
func (a *app) jobBasicTab(c *ui.Context) {
	theme := c.Theme()
	ui.Field(c, "任务名称", func() {
		ui.TextInput(c, &a.jobForm.Name).Label("任务名称")
	}).Error(a.jobForm.Error)
	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "源数据源", func() {
			ui.Select(c, &a.jobForm.ReaderDS, a.dataSourceNames()).Label("源数据源")
		})
		ui.Field(c, "目标数据源", func() {
			ui.Select(c, &a.jobForm.WriterDS, a.dataSourceNames()).Label("目标数据源")
		})
	})
	if len(a.dataSources) == 0 {
		ui.Text(c, "还没有数据源，请先到「数据源」页面添加。").FontSize(12).
			TextColor(theme.TextMuted)
	}
}

// jobReaderTab builds the tab with the parameters of the reader.
func (a *app) jobReaderTab(c *ui.Context) {
	readerDS := a.dataSourceByName(a.jobForm.ReaderDS)
	if readerDS == nil {
		ui.Text(c, "请先在「基本」里选择源数据源。").TextColor(c.Theme().TextMuted)
		return
	}
	name, param, ok := pluginFor(readerDS.Type, "reader")
	if ok && a.jobForm.ReaderName != name {
		a.jobForm.ReaderName = name
		a.jobForm.ReaderParam = param
	}
	schema, found := config.ReaderSchema(readerDS.Type)
	if !found {
		return
	}
	ui.Scroll(c).Grow(1).Children(func() {
		paramEditor(c, schema, a.jobForm.ReaderParam, a.jobForm.ReaderValue)
	})
}

// jobWriterTab builds the tab with the parameters of the writer.
func (a *app) jobWriterTab(c *ui.Context) {
	writerDS := a.dataSourceByName(a.jobForm.WriterDS)
	if writerDS == nil {
		ui.Text(c, "请先在「基本」里选择目标数据源。").TextColor(c.Theme().TextMuted)
		return
	}
	name, param, ok := pluginFor(writerDS.Type, "writer")
	if ok && a.jobForm.WriterName != name {
		a.jobForm.WriterName = name
		a.jobForm.WriterParam = param
	}
	schema, found := config.WriterSchema(writerDS.Type)
	if !found {
		return
	}
	ui.Scroll(c).Grow(1).Children(func() {
		paramEditor(c, schema, a.jobForm.WriterParam, a.jobForm.WriterValue)
	})
}

// jobSpeedForm builds the form of the speed of a job.
func (a *app) jobSpeedForm(c *ui.Context) {
	byteText := strconv.Itoa(a.jobForm.Setting.BytePerSecond)
	recordText := strconv.Itoa(a.jobForm.Setting.RecordPerSecond)
	channelText := strconv.Itoa(a.jobForm.Setting.ChannelCount)
	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "字节/秒", func() {
			ui.TextInput(c, &byteText).Label("字节每秒")
		})
		ui.Field(c, "记录/秒", func() {
			ui.TextInput(c, &recordText).Label("记录每秒")
		})
		ui.Field(c, "通道数", func() {
			ui.TextInput(c, &channelText).Label("通道数")
		})
	})
	a.jobForm.Setting.BytePerSecond, _ = strconv.Atoi(byteText)
	a.jobForm.Setting.RecordPerSecond, _ = strconv.Atoi(recordText)
	a.jobForm.Setting.ChannelCount, _ = strconv.Atoi(channelText)
}

// saveJob stores the job of the editor.
func (a *app) saveJob(c *ui.Context) {
	if a.jobForm.Name == "" {
		a.jobForm.Error = "任务名称不能为空"
		return
	}
	reader := a.dataSourceByName(a.jobForm.ReaderDS)
	writer := a.dataSourceByName(a.jobForm.WriterDS)
	if reader == nil || writer == nil {
		a.jobForm.Error = "请选择源数据源和目标数据源"
		return
	}
	job := &config.JobConfig{
		ID:       a.jobForm.ID,
		Name:     a.jobForm.Name,
		ReaderDS: reader.ID,
		WriterDS: writer.ID,
		Reader:   config.PluginConfig{Name: a.jobForm.ReaderName, Parameter: a.jobForm.ReaderParam},
		Writer:   config.PluginConfig{Name: a.jobForm.WriterName, Parameter: a.jobForm.WriterParam},
		Setting:  a.jobForm.Setting.WithDefaults(),
	}
	var err error
	if job.ID == 0 {
		job.ID, err = a.store.CreateJob(job)
	} else {
		err = a.store.UpdateJob(job)
	}
	if err != nil {
		a.jobForm.Error = err.Error()
		return
	}
	a.reloadJobs()
	a.jobDialog = false
	c.Toast("已保存任务 " + job.Name)
}

// deleteJob deletes the job the user chose.
func (a *app) deleteJob(c *ui.Context) {
	if !a.jobSelected() {
		return
	}
	job := a.jobs[jobListSelected]
	if err := a.store.DeleteJob(job.ID); err != nil {
		a.status = err.Error()
		c.Toast("删除失败：" + err.Error())
		return
	}
	a.reloadJobs()
	jobListSelected = -1
	c.Toast("已删除任务 " + job.Name)
}

// runJob runs the job the user chose.
func (a *app) runJob(index int) {
	if index < 0 || index >= len(a.jobs) {
		return
	}
	job := a.jobs[index]
	reader := a.dataSourceByID(job.ReaderDS)
	writer := a.dataSourceByID(job.WriterDS)
	if reader == nil || writer == nil {
		a.status = "任务的数据源已经不存在"
		return
	}
	a.busy = true
	a.status = "同步中…"
	go func() {
		result, err := a.runner.RunJob(context.Background(), &job, reader, writer,
			func(p runner.Progress) {
				a.update(func() {
					a.status = fmt.Sprintf("同步中，已处理 %d 行", p.RowsRead)
				})
			})
		runErr := a.recordJobRun(&job, result, err)
		a.update(func() {
			a.busy = false
			a.reloadRuns()
			switch {
			case runErr != nil:
				a.status = runErr.Error()
			case err != nil:
				a.status = "同步失败：" + err.Error()
			default:
				a.status = fmt.Sprintf("同步完成，共处理 %d 行", result.RowsRead)
			}
		})
	}()
}

// recordJobRun stores the result of a job run.
func (a *app) recordJobRun(job *config.JobConfig, result runner.Result, runErr error) error {
	run := &config.Run{
		Kind:        config.RunKindJob,
		RefID:       job.ID,
		Name:        job.Name,
		Status:      result.Status,
		Total:       1,
		RowsRead:    result.RowsRead,
		RowsWritten: result.RowsWritten,
		Error:       result.Error,
		LogPath:     result.LogPath,
		StartedAt:   result.StartedAt,
		FinishedAt:  result.FinishedAt,
		CreatedAt:   time.Now(),
	}
	if run.StartedAt.IsZero() {
		run.StartedAt = time.Now()
	}
	if run.FinishedAt.IsZero() {
		run.FinishedAt = run.StartedAt
	}
	if run.Status == config.RunCompleted {
		run.Done = 1
	} else {
		run.Failed = 1
	}
	if runErr != nil && run.Error == "" {
		run.Error = runErr.Error()
	}
	_, err := a.store.CreateRun(run)
	return err
}

// dataSourceByID returns the data source with the given id.
func (a *app) dataSourceByID(id int64) *config.DataSource {
	for i := range a.dataSources {
		if a.dataSources[i].ID == id {
			return &a.dataSources[i]
		}
	}
	return nil
}
