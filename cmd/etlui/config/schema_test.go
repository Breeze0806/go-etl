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
	"sort"
	"strings"
	"testing"
)

var schemaFieldKinds = []FieldKind{
	FieldText, FieldPassword, FieldInt, FieldFloat, FieldBool,
	FieldSelect, FieldColumns, FieldFilePath, FieldURL,
}

var (
	dbReaderKeys = []string{
		"username", "password", "connection.url", "connection.table.db",
		"connection.table.schema", "connection.table.name", "column", "where",
		"split.key", "split.timeAccuracy", "split.range.type",
		"split.range.layout", "split.range.left", "split.range.right",
		"querySql", "trimChar",
	}
	dbWriterKeys = []string{
		"username", "password", "connection.url", "connection.table.db",
		"connection.table.schema", "connection.table.name", "column",
		"writeMode", "batchSize", "batchTimeout", "preSql", "postSql",
	}
	postgresWriterKeys = append(append([]string{}, dbWriterKeys...), "upsertSql")
	csvReaderKeys      = []string{
		"path", "column", "encoding", "delimiter", "nullFormat", "startRow",
		"comment", "compress",
	}
	csvWriterKeys = []string{
		"path", "column", "encoding", "delimiter", "nullFormat", "hasHeader",
		"header", "compress", "batchSize", "batchTimeout",
	}
	xlsxReaderKeys = []string{
		"xlsxs", "sheet", "column", "nullFormat", "startRow",
	}
	xlsxWriterKeys = []string{
		"xlsxs", "sheets", "column", "nullFormat", "hasHeader", "header",
		"sheetRow", "batchSize", "batchTimeout",
	}
)

func TestAllReaderSchemas(t *testing.T) {
	schemas := AllReaderSchemas()
	if len(schemas) != len(AllDataSourceTypes) {
		t.Fatalf("got %v reader schemas, want %v", len(schemas), len(AllDataSourceTypes))
	}
	for _, s := range schemas {
		if s.Role != RoleReader {
			t.Errorf("%v: got role %v, want %v", s.PluginName, s.Role, RoleReader)
		}
		if s.DSType == "" {
			t.Errorf("%v: got an empty data source type", s.PluginName)
		}
		if len(s.Fields) == 0 {
			t.Errorf("%v: got no field", s.PluginName)
		}
	}
}

func TestAllWriterSchemas(t *testing.T) {
	schemas := AllWriterSchemas()
	if len(schemas) != len(AllDataSourceTypes) {
		t.Fatalf("got %v writer schemas, want %v", len(schemas), len(AllDataSourceTypes))
	}
	for _, s := range schemas {
		if s.Role != RoleWriter {
			t.Errorf("%v: got role %v, want %v", s.PluginName, s.Role, RoleWriter)
		}
		if s.DSType == "" {
			t.Errorf("%v: got an empty data source type", s.PluginName)
		}
		if len(s.Fields) == 0 {
			t.Errorf("%v: got no field", s.PluginName)
		}
	}
}

func TestPluginSchemaCoverage(t *testing.T) {
	for _, dsType := range AllDataSourceTypes {
		dsType := dsType
		t.Run(string(dsType), func(t *testing.T) {
			reader, ok := ReaderSchema(dsType)
			if !ok {
				t.Fatalf("got no reader schema of %v", dsType)
			}
			if reader.PluginName != dsType.ReaderName() {
				t.Errorf("got reader plugin %v, want %v", reader.PluginName, dsType.ReaderName())
			}
			if reader.DSType != string(dsType) {
				t.Errorf("got data source type %v, want %v", reader.DSType, dsType)
			}
			writer, ok := WriterSchema(dsType)
			if !ok {
				t.Fatalf("got no writer schema of %v", dsType)
			}
			if writer.PluginName != dsType.WriterName() {
				t.Errorf("got writer plugin %v, want %v", writer.PluginName, dsType.WriterName())
			}
			if writer.DSType != string(dsType) {
				t.Errorf("got data source type %v, want %v", writer.DSType, dsType)
			}
		})
	}
}

func TestUnknownSchema(t *testing.T) {
	if _, ok := ReaderSchema("unknown"); ok {
		t.Error("got a reader schema of an unknown data source type")
	}
	if _, ok := WriterSchema("unknown"); ok {
		t.Error("got a writer schema of an unknown data source type")
	}
}

func TestSchemaFieldKeys(t *testing.T) {
	tests := []struct {
		name string
		ds   DataSourceType
		role string
		keys []string
	}{
		{name: "mysqlreader", ds: DataSourceMySQL, role: RoleReader, keys: dbReaderKeys},
		{name: "postgresreader", ds: DataSourcePostgres, role: RoleReader, keys: dbReaderKeys},
		{name: "oraclereader", ds: DataSourceOracle, role: RoleReader, keys: dbReaderKeys},
		{name: "db2reader", ds: DataSourceDB2, role: RoleReader, keys: dbReaderKeys},
		{name: "sqlserverreader", ds: DataSourceSQLServer, role: RoleReader, keys: dbReaderKeys},
		{name: "sqlite3reader", ds: DataSourceSQLite3, role: RoleReader, keys: dbReaderKeys},
		{name: "dmreader", ds: DataSourceDameng, role: RoleReader, keys: dbReaderKeys},
		{name: "csvreader", ds: DataSourceCSV, role: RoleReader, keys: csvReaderKeys},
		{name: "xlsxreader", ds: DataSourceXLSX, role: RoleReader, keys: xlsxReaderKeys},
		{name: "mysqlwriter", ds: DataSourceMySQL, role: RoleWriter, keys: dbWriterKeys},
		{name: "postgreswriter", ds: DataSourcePostgres, role: RoleWriter, keys: postgresWriterKeys},
		{name: "oraclewriter", ds: DataSourceOracle, role: RoleWriter, keys: dbWriterKeys},
		{name: "db2writer", ds: DataSourceDB2, role: RoleWriter, keys: dbWriterKeys},
		{name: "sqlserverwriter", ds: DataSourceSQLServer, role: RoleWriter, keys: dbWriterKeys},
		{name: "sqlite3writer", ds: DataSourceSQLite3, role: RoleWriter, keys: dbWriterKeys},
		{name: "dmwriter", ds: DataSourceDameng, role: RoleWriter, keys: dbWriterKeys},
		{name: "csvwriter", ds: DataSourceCSV, role: RoleWriter, keys: csvWriterKeys},
		{name: "xlsxwriter", ds: DataSourceXLSX, role: RoleWriter, keys: xlsxWriterKeys},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			var schema PluginSchema
			var ok bool
			if tt.role == RoleReader {
				schema, ok = ReaderSchema(tt.ds)
			} else {
				schema, ok = WriterSchema(tt.ds)
			}
			if !ok {
				t.Fatalf("got no schema of %v", tt.name)
			}
			got := make([]string, 0, len(schema.Fields))
			for _, f := range schema.Fields {
				got = append(got, f.Key)
			}
			sort.Strings(got)
			want := append([]string{}, tt.keys...)
			sort.Strings(want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got the field keys %v, want %v", got, want)
			}
		})
	}
}

func TestSchemaFieldValidity(t *testing.T) {
	schemas := append(AllReaderSchemas(), AllWriterSchemas()...)
	for _, s := range schemas {
		s := s
		t.Run(s.PluginName, func(t *testing.T) {
			keys := map[string]bool{}
			required := 0
			for _, f := range s.Fields {
				if f.Key == "" {
					t.Errorf("got a field without a key")
					continue
				}
				for _, seg := range strings.Split(f.Key, ".") {
					if seg == "" {
						t.Errorf("the key %v is not a valid dotted path", f.Key)
					}
				}
				if keys[f.Key] {
					t.Errorf("the key %v is used twice", f.Key)
				}
				keys[f.Key] = true
				if f.Label == "" {
					t.Errorf("the key %v has no label", f.Key)
				}
				if f.Hint == "" {
					t.Errorf("the key %v has no hint", f.Key)
				}
				kind := false
				for _, k := range schemaFieldKinds {
					if f.Kind == k {
						kind = true
						break
					}
				}
				if !kind {
					t.Errorf("the key %v has the unknown kind %v", f.Key, f.Kind)
				}
				if f.Kind == FieldSelect && len(f.Options) == 0 {
					t.Errorf("the select key %v has no option", f.Key)
				}
				if f.Required {
					required++
				}
			}
			if required == 0 {
				t.Errorf("got no required field")
			}
		})
	}
}

func TestSchemaRequiredFields(t *testing.T) {
	tests := []struct {
		name string
		ds   DataSourceType
		role string
		keys []string
	}{
		{name: "mysqlreader", ds: DataSourceMySQL, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "postgresreader", ds: DataSourcePostgres, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "oraclereader", ds: DataSourceOracle, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "db2reader", ds: DataSourceDB2, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "sqlserverreader", ds: DataSourceSQLServer, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "sqlite3reader", ds: DataSourceSQLite3, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "dmreader", ds: DataSourceDameng, role: RoleReader,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "mysqlwriter", ds: DataSourceMySQL, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "postgreswriter", ds: DataSourcePostgres, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "oraclewriter", ds: DataSourceOracle, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "db2writer", ds: DataSourceDB2, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "sqlserverwriter", ds: DataSourceSQLServer, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "sqlite3writer", ds: DataSourceSQLite3, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "dmwriter", ds: DataSourceDameng, role: RoleWriter,
			keys: []string{"username", "password", "connection.url", "connection.table.name", "column"}},
		{name: "csvreader", ds: DataSourceCSV, role: RoleReader, keys: []string{"path"}},
		{name: "csvwriter", ds: DataSourceCSV, role: RoleWriter, keys: []string{"path"}},
		{name: "xlsxreader", ds: DataSourceXLSX, role: RoleReader, keys: []string{"xlsxs", "sheet"}},
		{name: "xlsxwriter", ds: DataSourceXLSX, role: RoleWriter, keys: []string{"xlsxs", "sheets"}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			var schema PluginSchema
			var ok bool
			if tt.role == RoleReader {
				schema, ok = ReaderSchema(tt.ds)
			} else {
				schema, ok = WriterSchema(tt.ds)
			}
			if !ok {
				t.Fatalf("got no schema of %v", tt.name)
			}
			required := map[string]bool{}
			for _, f := range schema.Fields {
				if f.Required {
					required[f.Key] = true
				}
			}
			for _, key := range tt.keys {
				if !required[key] {
					t.Errorf("the key %v is not required", key)
				}
			}
		})
	}
}

func TestWriteModeOptions(t *testing.T) {
	tests := []struct {
		ds   DataSourceType
		want []string
	}{
		{ds: DataSourceMySQL, want: []string{"insert", "replace"}},
		{ds: DataSourcePostgres, want: []string{"insert", "copyIn", "upsert"}},
		{ds: DataSourceSQLServer, want: []string{"insert", "copyIn"}},
		{ds: DataSourceOracle, want: []string{"insert"}},
		{ds: DataSourceDB2, want: []string{"insert"}},
		{ds: DataSourceSQLite3, want: []string{"insert"}},
		{ds: DataSourceDameng, want: []string{"insert"}},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(string(tt.ds), func(t *testing.T) {
			schema, ok := WriterSchema(tt.ds)
			if !ok {
				t.Fatalf("got no writer schema of %v", tt.ds)
			}
			var got []string
			for _, f := range schema.Fields {
				if f.Key == "writeMode" {
					got = f.Options
				}
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got the write modes %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultParameter(t *testing.T) {
	tests := []struct {
		name  string
		ds    DataSourceType
		role  string
		key   string
		want  any
		unset string
	}{
		{name: "mysqlwriter column", ds: DataSourceMySQL, role: RoleWriter,
			key: "column", want: []any{"*"}},
		{name: "mysqlwriter writeMode", ds: DataSourceMySQL, role: RoleWriter,
			key: "writeMode", want: "insert"},
		{name: "mysqlwriter batchSize", ds: DataSourceMySQL, role: RoleWriter,
			key: "batchSize", want: 1000},
		{name: "mysqlwriter batchTimeout", ds: DataSourceMySQL, role: RoleWriter,
			key: "batchTimeout", want: "1s"},
		{name: "mysqlwriter preSql unset", ds: DataSourceMySQL, role: RoleWriter,
			key: "preSql", unset: "preSql"},
		{name: "mysqlreader column", ds: DataSourceMySQL, role: RoleReader,
			key: "column", want: []any{"*"}},
		{name: "mysqlreader where", ds: DataSourceMySQL, role: RoleReader,
			key: "where", want: ""},
		{name: "mysqlreader trimChar", ds: DataSourceMySQL, role: RoleReader,
			key: "trimChar", want: false},
		{name: "mysqlreader split key unset", ds: DataSourceMySQL, role: RoleReader,
			key: "split.key", unset: "split.key"},
		{name: "csvwriter batchSize", ds: DataSourceCSV, role: RoleWriter,
			key: "batchSize", want: 1000},
		{name: "csvwriter encoding", ds: DataSourceCSV, role: RoleWriter,
			key: "encoding", want: "utf-8"},
		{name: "csvwriter compress", ds: DataSourceCSV, role: RoleWriter,
			key: "compress", want: "none"},
		{name: "csvreader startRow", ds: DataSourceCSV, role: RoleReader,
			key: "startRow", want: 1},
		{name: "xlsxwriter sheetRow", ds: DataSourceXLSX, role: RoleWriter,
			key: "sheetRow", want: 1048576},
		{name: "xlsxreader startRow", ds: DataSourceXLSX, role: RoleReader,
			key: "startRow", want: 1},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			var schema PluginSchema
			var ok bool
			if tt.role == RoleReader {
				schema, ok = ReaderSchema(tt.ds)
			} else {
				schema, ok = WriterSchema(tt.ds)
			}
			if !ok {
				t.Fatalf("got no schema of %v", tt.name)
			}
			param := DefaultParameter(schema)
			if tt.unset != "" {
				if _, ok := GetParam(param, tt.unset); ok {
					t.Errorf("got the parameter %v, want it unset", tt.unset)
				}
				return
			}
			got, ok := GetParam(param, tt.key)
			if !ok {
				t.Fatalf("got no parameter %v", tt.key)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got the parameter %v of %v, want %v", got, tt.key, tt.want)
			}
		})
	}
}

func TestDefaultParameterNested(t *testing.T) {
	schema, ok := ReaderSchema(DataSourceMySQL)
	if !ok {
		t.Fatal("got no reader schema of mysql")
	}
	param := DefaultParameter(schema)
	got, ok := GetParam(param, "split.timeAccuracy")
	if !ok {
		t.Fatal("got no split.timeAccuracy parameter")
	}
	if got != "day" {
		t.Errorf("got the split.timeAccuracy parameter %v, want day", got)
	}
	split, ok := GetParam(param, "split")
	if !ok {
		t.Fatal("got no split parameter")
	}
	m, ok := split.(map[string]any)
	if !ok {
		t.Fatalf("got the split parameter of the type %T", split)
	}
	if _, ok := m["timeAccuracy"]; !ok {
		t.Error("got no split.timeAccuracy parameter")
	}
}

func TestDefaultParameterIsIndependent(t *testing.T) {
	schema, ok := ReaderSchema(DataSourceMySQL)
	if !ok {
		t.Fatal("got no reader schema of mysql")
	}
	first := DefaultParameter(schema)
	second := DefaultParameter(schema)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("got the parameters %v and %v, want them equal", first, second)
	}
	SetParam(first, "column", []any{"id"})
	got, ok := GetParam(second, "column")
	if !ok {
		t.Fatal("got no column parameter")
	}
	if !reflect.DeepEqual(got, []any{"*"}) {
		t.Fatalf("got the column parameter %v, want it independent of the first one", got)
	}
}

func TestSchemaIsIndependent(t *testing.T) {
	schema, ok := ReaderSchema(DataSourceMySQL)
	if !ok {
		t.Fatal("got no reader schema of mysql")
	}
	if len(schema.Fields) == 0 {
		t.Fatal("got no field")
	}
	schema.Fields[0].Key = "changed"
	other, ok := ReaderSchema(DataSourceMySQL)
	if !ok {
		t.Fatal("got no reader schema of mysql")
	}
	if other.Fields[0].Key == "changed" {
		t.Error("the schema registry was changed by the caller")
	}
}
