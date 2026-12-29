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

// Package config holds the configuration model of the go-etl desktop UI.
//
// The model mirrors the go-etl job configuration so that every configuration
// saved by the UI can be exported as a job configuration file that the
// go-etl command line tool understands.
package config

import (
	"fmt"
	"strconv"
	"time"
)

// DataSourceType is the type of a data source.
type DataSourceType string

// The supported data source types.
const (
	DataSourceMySQL     DataSourceType = "mysql"
	DataSourcePostgres  DataSourceType = "postgres"
	DataSourceOracle    DataSourceType = "oracle"
	DataSourceDB2       DataSourceType = "db2"
	DataSourceSQLServer DataSourceType = "sqlserver"
	DataSourceSQLite3   DataSourceType = "sqlite3"
	DataSourceDameng    DataSourceType = "dm"
	DataSourceCSV       DataSourceType = "csv"
	DataSourceXLSX      DataSourceType = "xlsx"
)

// AllDataSourceTypes lists every supported data source type.
var AllDataSourceTypes = []DataSourceType{
	DataSourceMySQL,
	DataSourcePostgres,
	DataSourceOracle,
	DataSourceDB2,
	DataSourceSQLServer,
	DataSourceSQLite3,
	DataSourceDameng,
	DataSourceCSV,
	DataSourceXLSX,
}

// Label returns the human readable name of the data source type.
func (t DataSourceType) Label() string {
	switch t {
	case DataSourceMySQL:
		return "MySQL"
	case DataSourcePostgres:
		return "PostgreSQL"
	case DataSourceOracle:
		return "Oracle"
	case DataSourceDB2:
		return "DB2"
	case DataSourceSQLServer:
		return "SQL Server"
	case DataSourceSQLite3:
		return "SQLite3"
	case DataSourceDameng:
		return "达梦 DM"
	case DataSourceCSV:
		return "CSV 文件"
	case DataSourceXLSX:
		return "Excel 文件"
	}
	return string(t)
}

// Valid reports whether the data source type is supported.
func (t DataSourceType) Valid() bool {
	for _, v := range AllDataSourceTypes {
		if v == t {
			return true
		}
	}
	return false
}

// IsFile reports whether the data source type reads or writes a local file
// instead of a database.
func (t DataSourceType) IsFile() bool {
	return t == DataSourceCSV || t == DataSourceXLSX
}

// IsDatabase reports whether the data source type is a relational database.
func (t DataSourceType) IsDatabase() bool {
	return t.Valid() && !t.IsFile()
}

// DefaultPort returns the default port of the data source type, or 0 when
// the type has no port.
func (t DataSourceType) DefaultPort() int {
	switch t {
	case DataSourceMySQL:
		return 3306
	case DataSourcePostgres:
		return 5432
	case DataSourceOracle:
		return 1521
	case DataSourceDB2:
		return 50000
	case DataSourceSQLServer:
		return 1433
	case DataSourceDameng:
		return 5236
	}
	return 0
}

// ReaderName returns the name of the go-etl reader plugin of the type.
func (t DataSourceType) ReaderName() string {
	switch t {
	case DataSourceCSV:
		return "csvreader"
	case DataSourceXLSX:
		return "xlsxreader"
	}
	return string(t) + "reader"
}

// WriterName returns the name of the go-etl writer plugin of the type.
func (t DataSourceType) WriterName() string {
	switch t {
	case DataSourceCSV:
		return "csvwriter"
	case DataSourceXLSX:
		return "xlsxwriter"
	}
	return string(t) + "writer"
}

// DataSource is a configured data source.
type DataSource struct {
	ID        int64             `json:"id"`
	Name      string            `json:"name"`
	Type      DataSourceType    `json:"type"`
	Host      string            `json:"host"`
	Port      int               `json:"port"`
	Username  string            `json:"username"`
	Password  string            `json:"password"`
	Database  string            `json:"database"`
	Schema    string            `json:"schema"`
	FilePath  string            `json:"file_path"`
	Extra     map[string]string `json:"extra,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

// PluginConfig is the configuration of a go-etl reader or writer plugin.
type PluginConfig struct {
	Name      string         `json:"name"`
	Parameter map[string]any `json:"parameter"`
}

// JobSetting is the speed and error limit configuration of a job.
type JobSetting struct {
	BytePerSecond     int     `json:"byte"`
	RecordPerSecond   int     `json:"record"`
	ChannelCount      int     `json:"channel"`
	ErrorLimitRecord  int     `json:"error_limit_record"`
	ErrorLimitPercent float64 `json:"error_limit_percent"`
}

// WithDefaults fills the unset speed values with the go-etl defaults.
func (s JobSetting) WithDefaults() JobSetting {
	if s.BytePerSecond <= 0 {
		s.BytePerSecond = 1048576
	}
	if s.RecordPerSecond <= 0 {
		s.RecordPerSecond = 500
	}
	if s.ChannelCount <= 0 {
		s.ChannelCount = 1
	}
	return s
}

// JobConfig is a single synchronization configuration.
type JobConfig struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	ReaderDS  int64        `json:"reader_ds"`
	WriterDS  int64        `json:"writer_ds"`
	Reader    PluginConfig `json:"reader"`
	Writer    PluginConfig `json:"writer"`
	Setting   JobSetting   `json:"setting"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// BatchItem is one source and destination table pair of a batch.
type BatchItem struct {
	Source    string   `json:"source"`
	Target    string   `json:"target"`
	WriteMode string   `json:"write_mode,omitempty"`
	Where     string   `json:"where,omitempty"`
	Columns   []string `json:"columns,omitempty"`
}

// BatchConfig is a batch synchronization configuration.
type BatchConfig struct {
	ID        int64        `json:"id"`
	Name      string       `json:"name"`
	ReaderDS  int64        `json:"reader_ds"`
	WriterDS  int64        `json:"writer_ds"`
	Reader    PluginConfig `json:"reader"`
	Writer    PluginConfig `json:"writer"`
	Setting   JobSetting   `json:"setting"`
	Items     []BatchItem  `json:"items"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// RunStatus is the status of a synchronization run.
type RunStatus string

// The supported run statuses.
const (
	RunPending   RunStatus = "pending"
	RunRunning   RunStatus = "running"
	RunCompleted RunStatus = "completed"
	RunFailed    RunStatus = "failed"
	RunCancelled RunStatus = "cancelled"
)

// Label returns the human readable name of the run status.
func (s RunStatus) Label() string {
	switch s {
	case RunPending:
		return "等待中"
	case RunRunning:
		return "运行中"
	case RunCompleted:
		return "成功"
	case RunFailed:
		return "失败"
	case RunCancelled:
		return "已取消"
	}
	return string(s)
}

// RunKind tells whether a run was started from a single job or a batch.
type RunKind string

// The supported run kinds.
const (
	RunKindJob   RunKind = "job"
	RunKindBatch RunKind = "batch"
)

// Run is the record of one synchronization run.
type Run struct {
	ID          int64     `json:"id"`
	Kind        RunKind   `json:"kind"`
	RefID       int64     `json:"ref_id"`
	Name        string    `json:"name"`
	Status      RunStatus `json:"status"`
	Total       int       `json:"total"`
	Done        int       `json:"done"`
	Failed      int       `json:"failed"`
	RowsRead    int64     `json:"rows_read"`
	RowsWritten int64     `json:"rows_written"`
	Error       string    `json:"error"`
	LogPath     string    `json:"log_path"`
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  time.Time `json:"finished_at"`
	CreatedAt   time.Time `json:"created_at"`
	Items       []RunItem `json:"items,omitempty"`
}

// RunItem is the record of one table pair inside a batch run.
type RunItem struct {
	ID          int64     `json:"id"`
	RunID       int64     `json:"run_id"`
	Seq         int       `json:"seq"`
	Source      string    `json:"source"`
	Target      string    `json:"target"`
	Status      RunStatus `json:"status"`
	RowsRead    int64     `json:"rows_read"`
	RowsWritten int64     `json:"rows_written"`
	Error       string    `json:"error"`
}

// ConnectionURL builds the go-etl connection url of the data source.
//
// The layout follows the examples of the go-etl project: MySQL uses
// tcp(host:port)/database, PostgreSQL uses postgres://host:port/database,
// SQL Server uses sqlserver://host:port?database=database, DB2 uses
// HOSTNAME=host;PORT=port;DATABASE=database, Oracle uses a connect string
// and DM uses host:port.
func (ds *DataSource) ConnectionURL() string {
	host := ds.Host
	if host == "" {
		host = "127.0.0.1"
	}
	port := ds.Port
	if port <= 0 {
		port = ds.Type.DefaultPort()
	}
	switch ds.Type {
	case DataSourceMySQL:
		return fmt.Sprintf("tcp(%s:%d)/%s?parseTime=false", host, port, ds.Database)
	case DataSourcePostgres:
		return fmt.Sprintf("postgres://%s:%d/%s?sslmode=disable&connect_timeout=2", host, port, ds.Database)
	case DataSourceSQLServer:
		return fmt.Sprintf("sqlserver://%s:%d?database=%s&encrypt=disable", host, port, ds.Database)
	case DataSourceDB2:
		return fmt.Sprintf("HOSTNAME=%s;PORT=%d;DATABASE=%s", host, port, ds.Database)
	case DataSourceOracle:
		service := ds.Database
		if service == "" {
			service = "xe"
		}
		return fmt.Sprintf("connectString=\"%s:%d/%s\" heterogeneousPool=false standaloneConnection=true"+
			" perSessionTimezone=1 timezone=\"Asia/Shanghai\"", host, port, service)
	case DataSourceDameng:
		return fmt.Sprintf("%s:%d", host, port)
	case DataSourceSQLite3:
		return ds.FilePath
	}
	return ""
}

// MergeConnection returns a copy of the plugin parameter with the connection
// information of the data source written into it.
//
// The data source owns the user name, the password, the connection url and
// the database and schema of the table. The parameter of the job owns the
// name of the table and every other setting, so the caller keeps them.
//
// A file data source owns the path of the file the plugin reads or writes.
func MergeConnection(param map[string]any, ds *DataSource, role string) map[string]any {
	out := CloneParam(param)
	if ds == nil {
		return out
	}
	if ds.Type.IsFile() {
		switch ds.Type {
		case DataSourceCSV:
			out["path"] = []any{ds.FilePath}
		case DataSourceXLSX:
			sheets := []any{}
			if v, ok := GetParam(out, "xlsxs.0.sheets"); ok {
				if list, ok := v.([]any); ok {
					sheets = list
				}
			}
			out["xlsxs"] = []any{map[string]any{
				"path":   ds.FilePath,
				"sheets": sheets,
			}}
		}
		return out
	}
	out["username"] = ds.Username
	out["password"] = ds.Password
	conn, _ := out["connection"].(map[string]any)
	if conn == nil {
		conn = map[string]any{}
	}
	conn["url"] = ds.ConnectionURL()
	table, _ := conn["table"].(map[string]any)
	if table == nil {
		table = map[string]any{}
	}
	if ds.Database != "" {
		table["db"] = ds.Database
	}
	if ds.Schema != "" {
		table["schema"] = ds.Schema
	}
	conn["table"] = table
	out["connection"] = conn
	_ = role
	return out
}

// FormatColumnList renders a column list as a comma separated string.
func FormatColumnList(cols []string) string {
	out := ""
	for i, c := range cols {
		if i > 0 {
			out += ","
		}
		out += c
	}
	return out
}

// ParseColumnList splits a comma separated column list.
func ParseColumnList(s string) []string {
	out := []string{}
	cur := ""
	for _, r := range s {
		switch r {
		case ',':
			if v := trimSpace(cur); v != "" {
				out = append(out, v)
			}
			cur = ""
		case ' ', '\t', '\n', '\r':
			if v := trimSpace(cur); v != "" {
				out = append(out, v)
			}
			cur = ""
		default:
			cur += string(r)
		}
	}
	if v := trimSpace(cur); v != "" {
		out = append(out, v)
	}
	return out
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

// FormatPort renders a port for display.
func FormatPort(port int) string {
	if port <= 0 {
		return ""
	}
	return strconv.Itoa(port)
}
