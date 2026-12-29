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

// The relational database readers and the writers share the parameter structs
// of datax/plugin/reader/dbms and datax/plugin/writer/dbms, so the schemas of
// the seven databases only differ in the write modes they support.

// dbReaderSchema returns the schema of the reader plugin of a relational
// database.
func dbReaderSchema(dsType DataSourceType) PluginSchema {
	return PluginSchema{
		PluginName: dsType.ReaderName(),
		DSType:     string(dsType),
		Role:       RoleReader,
		Fields: append(dbConnectionFields(dsType, RoleReader),
			dbReaderFields()...),
	}
}

// dbWriterSchema returns the schema of the writer plugin of a relational
// database.
func dbWriterSchema(dsType DataSourceType) PluginSchema {
	return PluginSchema{
		PluginName: dsType.WriterName(),
		DSType:     string(dsType),
		Role:       RoleWriter,
		Fields: append(dbConnectionFields(dsType, RoleWriter),
			dbWriterFields(dsType)...),
	}
}

// dbConnectionFields returns the connection fields of a database plugin.
//
// The url, the user name and the password belong to the data source of the
// UI, the table name belongs to the job.
func dbConnectionFields(dsType DataSourceType, role string) []Field {
	nameLabel, nameHint := "源表名", "读取的源表名称"
	if role == RoleWriter {
		nameLabel, nameHint = "目标表名", "写入的目标表名称"
	}
	return []Field{
		{
			Key:      "username",
			Label:    "用户名",
			Kind:     FieldText,
			Required: true,
			Hint:     "数据库登录用户名",
		},
		{
			Key:      "password",
			Label:    "密码",
			Kind:     FieldPassword,
			Required: true,
			Hint:     "数据库登录密码",
		},
		{
			Key:      "connection.url",
			Label:    "连接地址",
			Kind:     FieldURL,
			Required: true,
			Hint:     dbURLHint(dsType),
		},
		{
			Key:   "connection.table.db",
			Label: "数据库",
			Kind:  FieldText,
			Hint:  "表所在的数据库名称",
		},
		{
			Key:   "connection.table.schema",
			Label: "Schema",
			Kind:  FieldText,
			Hint:  "表所在的模式名称",
		},
		{
			Key:      "connection.table.name",
			Label:    nameLabel,
			Kind:     FieldText,
			Required: true,
			Hint:     nameHint,
		},
	}
}

// dbReaderFields returns the query fields of a database reader.
func dbReaderFields() []Field {
	return []Field{
		{
			Key:      "column",
			Label:    "列清单",
			Kind:     FieldColumns,
			Required: true,
			Hint:     "需要同步的列名列表，[\"*\"] 表示全部列，支持列裁剪与列重排",
			Default:  []any{"*"},
		},
		{
			Key:     "where",
			Label:   "过滤条件",
			Kind:    FieldText,
			Hint:    "查询语句的 WHERE 条件",
			Default: "",
		},
		{
			Key:   "split.key",
			Label: "分片键",
			Kind:  FieldText,
			Hint:  "分片字段名，字段类型需为 bigInt、string 或 time",
		},
		{
			Key:     "split.timeAccuracy",
			Label:   "分片时间精度",
			Kind:    FieldSelect,
			Options: []string{"day", "min", "s", "ms", "us", "ns"},
			Hint:    "时间分片的最小单位，如 day、minute",
			Default: "day",
		},
		{
			Key:     "split.range.type",
			Label:   "分片范围类型",
			Kind:    FieldSelect,
			Options: []string{"bigInt", "string", "time"},
			Hint:    "分片键的值类型",
		},
		{
			Key:   "split.range.layout",
			Label: "分片时间格式",
			Kind:  FieldText,
			Hint:  "时间分片的时间格式，如 yyyy-MM-dd",
		},
		{
			Key:   "split.range.left",
			Label: "分片起始值",
			Kind:  FieldText,
			Hint:  "分片范围的左边界",
		},
		{
			Key:   "split.range.right",
			Label: "分片结束值",
			Kind:  FieldText,
			Hint:  "分片范围的右边界",
		},
		{
			Key:   "querySql",
			Label: "查询 SQL",
			Kind:  FieldText,
			Hint:  "自定义查询语句，多条以分号分隔；配置后忽略表名、列清单与过滤条件",
		},
		{
			Key:     "trimChar",
			Label:   "去除首尾空格",
			Kind:    FieldBool,
			Hint:    "是否去除字符类型字段的首尾空格",
			Default: false,
		},
	}
}

// dbWriterFields returns the write fields of a database writer.
func dbWriterFields(dsType DataSourceType) []Field {
	fields := []Field{
		{
			Key:      "column",
			Label:    "列清单",
			Kind:     FieldColumns,
			Required: true,
			Hint:     "需要写入的列名列表，[\"*\"] 表示全部列，支持列裁剪与列重排",
			Default:  []any{"*"},
		},
		{
			Key:     "writeMode",
			Label:   "写入模式",
			Kind:    FieldSelect,
			Options: writeModeOptions(dsType),
			Hint:    "写入目标表的方式",
			Default: "insert",
		},
		{
			Key:     "batchSize",
			Label:   "批次大小",
			Kind:    FieldInt,
			Hint:    "单次写入的最大记录数",
			Default: 1000,
		},
		{
			Key:     "batchTimeout",
			Label:   "批次超时",
			Kind:    FieldText,
			Hint:    "单次写入的最长时间，如 1s、500ms、1000us",
			Default: "1s",
		},
		{
			Key:   "preSql",
			Label: "预执行 SQL",
			Kind:  FieldText,
			Hint:  "写入前执行的语句，多条以分号分隔，不能包含 select",
		},
		{
			Key:   "postSql",
			Label: "后执行 SQL",
			Kind:  FieldText,
			Hint:  "写入后执行的语句，多条以分号分隔，不能包含 select",
		},
	}
	if dsType == DataSourcePostgres {
		fields = append(fields, Field{
			Key:   "upsertSql",
			Label: "更新 SQL",
			Kind:  FieldText,
			Hint:  "upsert 写入模式下主键冲突时的更新语句，如 ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name",
		})
	}
	return fields
}

// writeModeOptions returns the write modes a database writer supports.
func writeModeOptions(dsType DataSourceType) []string {
	switch dsType {
	case DataSourceMySQL:
		return []string{"insert", "replace"}
	case DataSourcePostgres:
		return []string{"insert", "copyIn", "upsert"}
	case DataSourceSQLServer:
		return []string{"insert", "copyIn"}
	}
	return []string{"insert"}
}

// dbURLHint returns the hint of the connection url of a database.
func dbURLHint(dsType DataSourceType) string {
	switch dsType {
	case DataSourceMySQL:
		return "连接地址，格式 tcp(主机:端口)/数据库"
	case DataSourcePostgres:
		return "连接地址，格式 postgres://主机:端口/数据库"
	case DataSourceOracle:
		return `连接地址，格式 connectString="主机:端口/服务名"`
	case DataSourceDB2:
		return "连接地址，格式 HOSTNAME=主机;PORT=端口;DATABASE=数据库"
	case DataSourceSQLServer:
		return "连接地址，格式 sqlserver://主机:端口?database=数据库"
	case DataSourceSQLite3:
		return "连接地址，SQLite3 数据库文件的本地路径"
	case DataSourceDameng:
		return "连接地址，格式 主机:端口"
	}
	return "数据库连接地址"
}
