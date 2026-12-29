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

// FieldKind is the kind of an editor the UI renders for a field.
type FieldKind string

// The kinds of the editors the UI renders for a field.
const (
	FieldText     FieldKind = "text"     // single line text
	FieldPassword FieldKind = "password" // single line text, masked
	FieldInt      FieldKind = "int"      // integer
	FieldFloat    FieldKind = "float"    // decimal number
	FieldBool     FieldKind = "bool"     // checkbox
	FieldSelect   FieldKind = "select"   // drop down, uses Options
	FieldColumns  FieldKind = "columns"  // repeatable list of column names (["*"] allowed)
	FieldFilePath FieldKind = "filepath" // list of local file paths
	FieldURL      FieldKind = "url"      // connection url, read only in the UI
)

// The roles of a go-etl plugin.
const (
	// RoleReader is the role of a reader plugin.
	RoleReader = "reader"
	// RoleWriter is the role of a writer plugin.
	RoleWriter = "writer"
)

// Field describes one editable parameter of a plugin.
type Field struct {
	Key      string    // dotted path inside the plugin parameter, e.g. "connection.table.name"
	Label    string    // Chinese label shown by the UI
	Kind     FieldKind // the editor the UI renders
	Options  []string  // allowed values for FieldSelect
	Required bool      // the value must be filled before the job runs
	Hint     string    // short Chinese help text
	Default  any       // default value used when the parameter does not set it
}

// PluginSchema describes the parameters of one go-etl plugin.
type PluginSchema struct {
	PluginName string  // "mysqlreader"
	DSType     string  // "mysql" — the data source type this plugin serves
	Role       string  // "reader" or "writer"
	Fields     []Field // the editable parameters of the plugin
}

var (
	readerSchemas = buildReaderSchemas()
	writerSchemas = buildWriterSchemas()
)

// ReaderSchema returns the schema of the reader plugin of a data source type.
func ReaderSchema(dsType DataSourceType) (PluginSchema, bool) {
	s, ok := readerSchemas[dsType]
	if !ok {
		return PluginSchema{}, false
	}
	return cloneSchema(s), true
}

// WriterSchema returns the schema of the writer plugin of a data source type.
func WriterSchema(dsType DataSourceType) (PluginSchema, bool) {
	s, ok := writerSchemas[dsType]
	if !ok {
		return PluginSchema{}, false
	}
	return cloneSchema(s), true
}

// AllReaderSchemas returns the schema of every reader plugin.
func AllReaderSchemas() []PluginSchema {
	return allSchemas(readerSchemas)
}

// AllWriterSchemas returns the schema of every writer plugin.
func AllWriterSchemas() []PluginSchema {
	return allSchemas(writerSchemas)
}

// DefaultParameter returns the default parameter map of a plugin, built from
// the schema defaults.
//
// The fields without a default are left out, the fields with a dotted key are
// written into the nested maps they belong to.
func DefaultParameter(schema PluginSchema) map[string]any {
	param := make(map[string]any)
	for _, f := range schema.Fields {
		if f.Default == nil {
			continue
		}
		SetParam(param, f.Key, cloneDefault(f.Default))
	}
	return param
}

func buildReaderSchemas() map[DataSourceType]PluginSchema {
	out := make(map[DataSourceType]PluginSchema, len(AllDataSourceTypes))
	for _, t := range AllDataSourceTypes {
		switch t {
		case DataSourceCSV:
			out[t] = csvReaderSchema(t)
		case DataSourceXLSX:
			out[t] = xlsxReaderSchema(t)
		default:
			out[t] = dbReaderSchema(t)
		}
	}
	return out
}

func buildWriterSchemas() map[DataSourceType]PluginSchema {
	out := make(map[DataSourceType]PluginSchema, len(AllDataSourceTypes))
	for _, t := range AllDataSourceTypes {
		switch t {
		case DataSourceCSV:
			out[t] = csvWriterSchema(t)
		case DataSourceXLSX:
			out[t] = xlsxWriterSchema(t)
		default:
			out[t] = dbWriterSchema(t)
		}
	}
	return out
}

func allSchemas(schemas map[DataSourceType]PluginSchema) []PluginSchema {
	out := make([]PluginSchema, 0, len(schemas))
	for _, t := range AllDataSourceTypes {
		s, ok := schemas[t]
		if !ok {
			continue
		}
		out = append(out, cloneSchema(s))
	}
	return out
}

func cloneSchema(s PluginSchema) PluginSchema {
	out := s
	out.Fields = make([]Field, len(s.Fields))
	for i, f := range s.Fields {
		f.Options = append([]string(nil), f.Options...)
		out.Fields[i] = f
	}
	return out
}

func cloneDefault(v any) any {
	switch t := v.(type) {
	case []any:
		out := make([]any, len(t))
		copy(out, t)
		return out
	case []string:
		out := make([]string, len(t))
		copy(out, t)
		return out
	}
	return v
}
