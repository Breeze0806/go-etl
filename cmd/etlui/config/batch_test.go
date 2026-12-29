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

package config

import (
	"reflect"
	"strings"
	"testing"
)

func testBatchConfig() BatchConfig {
	return BatchConfig{
		ID:       7,
		Name:     "批次一",
		ReaderDS: 1,
		WriterDS: 2,
		Reader: PluginConfig{
			Name: "mysqlreader",
			Parameter: map[string]any{
				"username": "root",
				"password": "123456",
				"where":    "id > 0",
			},
		},
		Writer: PluginConfig{
			Name: "postgreswriter",
			Parameter: map[string]any{
				"username":  "postgres",
				"writeMode": "copyIn",
			},
		},
		Setting: JobSetting{
			BytePerSecond:     1048576,
			RecordPerSecond:   500,
			ChannelCount:      4,
			ErrorLimitRecord:  10,
			ErrorLimitPercent: 0.1,
		},
		Items: []BatchItem{
			{
				Source:    "table1",
				Target:    "table1_copy",
				WriteMode: "insert",
				Where:     "id > 0",
				Columns:   []string{"id", "name", "email"},
			},
			{
				Source: "table2",
				Target: "table2_copy",
			},
		},
	}
}

func TestExportImportBatchCSV(t *testing.T) {
	items := testBatchConfig().Items
	data, err := ExportBatchCSV(items)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	got, err := ImportBatchCSV(data)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("got the items %v, want %v", got, items)
	}
}

func TestExportBatchCSVHeader(t *testing.T) {
	data, err := ExportBatchCSV(nil)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) != 1 {
		t.Fatalf("got the lines %v, want one header line", lines)
	}
	if lines[0] != strings.Join(BatchCSVHeader, ",") {
		t.Errorf("got the header %v, want %v", lines[0], strings.Join(BatchCSVHeader, ","))
	}
}

func TestExportBatchCSVQuotedColumns(t *testing.T) {
	items := []BatchItem{
		{Source: "table1", Target: "table1_copy", Columns: []string{"id", "name", "email"}},
	}
	data, err := ExportBatchCSV(items)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if !strings.Contains(string(data), `"id,name,email"`) {
		t.Errorf("got the csv %v, want the quoted column list", string(data))
	}
}

func TestImportBatchCSVWithHeader(t *testing.T) {
	data := []byte("source_table,target_table,write_mode,where,columns\n" +
		"table1,table1_copy,insert,id > 0,\"id,name,email\"\n" +
		"table2,table2_copy,replace,,\n")
	got, err := ImportBatchCSV(data)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	want := []BatchItem{
		{
			Source:    "table1",
			Target:    "table1_copy",
			WriteMode: "insert",
			Where:     "id > 0",
			Columns:   []string{"id", "name", "email"},
		},
		{
			Source:    "table2",
			Target:    "table2_copy",
			WriteMode: "replace",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got the items %v, want %v", got, want)
	}
}

func TestImportBatchCSVLegacy(t *testing.T) {
	tests := []struct {
		name string
		data string
		want []BatchItem
	}{
		{
			name: "without a header row",
			data: "table1,table1_copy\ntable2,table2_copy\n",
			want: []BatchItem{
				{Source: "table1", Target: "table1_copy"},
				{Source: "table2", Target: "table2_copy"},
			},
		},
		{
			name: "with a header row",
			data: "source_table,target_table\ntable1,table1_copy\n",
			want: []BatchItem{
				{Source: "table1", Target: "table1_copy"},
			},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got, err := ImportBatchCSV([]byte(tt.data))
			if err != nil {
				t.Fatalf("got the error %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got the items %v, want %v", got, tt.want)
			}
		})
	}
}

func TestImportBatchCSVHeaderlessFiveColumns(t *testing.T) {
	data := []byte("table1,table1_copy,insert,id > 0,\"id,name,email\"\n" +
		"table2,table2_copy,insert,,\"id,name\"\n")
	got, err := ImportBatchCSV(data)
	if err == nil {
		t.Fatalf("got the items %v, want an error", got)
	}
	if !strings.Contains(err.Error(), "batch csv") {
		t.Errorf("got the error %v, want a batch csv error", err)
	}
}

func TestImportBatchCSVEmpty(t *testing.T) {
	got, err := ImportBatchCSV(nil)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("got the items %v, want none", got)
	}
}

func TestImportBatchCSVInvalid(t *testing.T) {
	data := []byte("table1,table1_copy,insert\n")
	if _, err := ImportBatchCSV(data); err == nil {
		t.Fatal("got no error, want an error")
	}
}

func TestExportImportBatchLegacyCSV(t *testing.T) {
	items := []BatchItem{
		{Source: "table1", Target: "table1_copy"},
		{Source: "table2", Target: "table2_copy"},
	}
	data, err := ExportBatchLegacyCSV(items)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if strings.Contains(string(data), "source_table") {
		t.Errorf("got the csv %v, want no header row", string(data))
	}
	got, err := ImportBatchCSV(data)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if !reflect.DeepEqual(got, items) {
		t.Fatalf("got the items %v, want %v", got, items)
	}
}

func TestExportImportBatchJSON(t *testing.T) {
	batch := testBatchConfig()
	data, err := ExportBatchJSON(batch)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if !strings.Contains(string(data), `"reader_ds"`) {
		t.Errorf("got the json %v, want the reader_ds key", string(data))
	}
	got, err := ImportBatchJSON(data)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if got.Name != batch.Name || got.ReaderDS != batch.ReaderDS || got.WriterDS != batch.WriterDS {
		t.Errorf("got the batch %v, want %v", got, batch)
	}
	if !reflect.DeepEqual(got.Setting, batch.Setting) {
		t.Errorf("got the setting %v, want %v", got.Setting, batch.Setting)
	}
	if !reflect.DeepEqual(got.Items, batch.Items) {
		t.Errorf("got the items %v, want %v", got.Items, batch.Items)
	}
	if got.Reader.Name != batch.Reader.Name {
		t.Errorf("got the reader %v, want %v", got.Reader, batch.Reader)
	}
	if !reflect.DeepEqual(got.Reader.Parameter, batch.Reader.Parameter) {
		t.Errorf("got the reader parameter %v, want %v",
			got.Reader.Parameter, batch.Reader.Parameter)
	}
}

func TestImportBatchJSONInvalid(t *testing.T) {
	if _, err := ImportBatchJSON([]byte("{")); err == nil {
		t.Fatal("got no error, want an error")
	}
}

func TestExportImportBatchYAML(t *testing.T) {
	batch := testBatchConfig()
	data, err := ExportBatchYAML(batch)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if !strings.Contains(string(data), "reader_ds:") {
		t.Errorf("got the yaml %v, want the reader_ds key", string(data))
	}
	if !strings.Contains(string(data), "name:") {
		t.Errorf("got the yaml %v, want the name key", string(data))
	}
	got, err := ImportBatchYAML(data)
	if err != nil {
		t.Fatalf("got the error %v", err)
	}
	if got.Name != batch.Name || got.ReaderDS != batch.ReaderDS || got.WriterDS != batch.WriterDS {
		t.Errorf("got the batch %v, want %v", got, batch)
	}
	if !reflect.DeepEqual(got.Setting, batch.Setting) {
		t.Errorf("got the setting %v, want %v", got.Setting, batch.Setting)
	}
	if !reflect.DeepEqual(got.Items, batch.Items) {
		t.Errorf("got the items %v, want %v", got.Items, batch.Items)
	}
	if got.Writer.Name != batch.Writer.Name {
		t.Errorf("got the writer %v, want %v", got.Writer, batch.Writer)
	}
	if !reflect.DeepEqual(got.Writer.Parameter, batch.Writer.Parameter) {
		t.Errorf("got the writer parameter %v, want %v",
			got.Writer.Parameter, batch.Writer.Parameter)
	}
}

func TestImportBatchYAMLInvalid(t *testing.T) {
	if _, err := ImportBatchYAML([]byte("\tname: [")); err == nil {
		t.Fatal("got no error, want an error")
	}
}
