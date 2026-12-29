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

// The file readers and the writers of go-etl share the parameter structs of
// storage/stream/file/csv and storage/stream/file/xlsx.

// The encoding and the compression a file plugin supports.
var (
	fileEncodingOptions = []string{"utf-8", "gbk"}
	fileCompressOptions = []string{"none", "gz", "zip"}
)

// csvReaderSchema returns the schema of the CSV reader plugin.
func csvReaderSchema(dsType DataSourceType) PluginSchema {
	fields := []Field{
		{
			Key:      "path",
			Label:    "文件路径",
			Kind:     FieldFilePath,
			Required: true,
			Hint:     "CSV 文件的绝对路径，可配置多个文件",
		},
	}
	fields = append(fields, fileColumnFields("CSV 文件的列序号从 1 开始")...)
	fields = append(fields, csvReaderTailFields()...)
	return PluginSchema{
		PluginName: dsType.ReaderName(),
		DSType:     string(dsType),
		Role:       RoleReader,
		Fields:     fields,
	}
}

// csvWriterSchema returns the schema of the CSV writer plugin.
func csvWriterSchema(dsType DataSourceType) PluginSchema {
	fields := []Field{
		{
			Key:      "path",
			Label:    "文件路径",
			Kind:     FieldFilePath,
			Required: true,
			Hint:     "CSV 文件的绝对路径，可配置多个文件，文件数需与读取分片数一致",
		},
	}
	fields = append(fields, fileColumnFields("CSV 文件的列序号从 1 开始")...)
	fields = append(fields, csvWriterTailFields()...)
	return PluginSchema{
		PluginName: dsType.WriterName(),
		DSType:     string(dsType),
		Role:       RoleWriter,
		Fields:     fields,
	}
}

// xlsxReaderSchema returns the schema of the Excel reader plugin.
func xlsxReaderSchema(dsType DataSourceType) PluginSchema {
	fields := []Field{
		{
			Key:      "xlsxs",
			Label:    "文件路径",
			Kind:     FieldFilePath,
			Required: true,
			Hint:     "Excel 文件的绝对路径，每个文件对应一个 xlsxs 条目，条目的 sheets 为工作表名列表",
		},
		{
			Key:      "sheet",
			Label:    "工作表",
			Kind:     FieldText,
			Required: true,
			Hint:     "读取的工作表名称",
		},
	}
	fields = append(fields, fileColumnFields("Excel 文件的列序号为列名，如 A、B、AA")...)
	fields = append(fields, xlsxReaderTailFields()...)
	return PluginSchema{
		PluginName: dsType.ReaderName(),
		DSType:     string(dsType),
		Role:       RoleReader,
		Fields:     fields,
	}
}

// xlsxWriterSchema returns the schema of the Excel writer plugin.
func xlsxWriterSchema(dsType DataSourceType) PluginSchema {
	fields := []Field{
		{
			Key:      "xlsxs",
			Label:    "文件路径",
			Kind:     FieldFilePath,
			Required: true,
			Hint:     "Excel 文件的绝对路径，每个文件对应一个 xlsxs 条目，条目的 sheets 为工作表名列表",
		},
		{
			Key:      "sheets",
			Label:    "工作表",
			Kind:     FieldColumns,
			Required: true,
			Hint:     "写入的工作表名称列表",
		},
	}
	fields = append(fields, fileColumnFields("Excel 文件的列序号为列名，如 A、B、AA")...)
	fields = append(fields, xlsxWriterTailFields()...)
	return PluginSchema{
		PluginName: dsType.WriterName(),
		DSType:     string(dsType),
		Role:       RoleWriter,
		Fields:     fields,
	}
}

// fileColumnFields returns the column field of a file plugin.
func fileColumnFields(indexHint string) []Field {
	return []Field{
		{
			Key:   "column",
			Label: "列清单",
			Kind:  FieldColumns,
			Hint: "列定义列表，格式为 序号:类型:格式；" + indexHint +
				"，类型可选 bool、bigInt、decimal、string、time，time 必须指定格式",
			Default: []any{},
		},
	}
}

// csvReaderTailFields returns the remaining fields of the CSV reader.
func csvReaderTailFields() []Field {
	return []Field{
		{
			Key:     "encoding",
			Label:   "编码",
			Kind:    FieldSelect,
			Options: fileEncodingOptions,
			Hint:    "CSV 文件的编码",
			Default: "utf-8",
		},
		{
			Key:     "delimiter",
			Label:   "分隔符",
			Kind:    FieldText,
			Hint:    "列分隔符，只支持单个字符",
			Default: ",",
		},
		{
			Key:   "nullFormat",
			Label: "空值表示",
			Kind:  FieldText,
			Hint:  "表示空值的字符串，如 \\N",
		},
		{
			Key:     "startRow",
			Label:   "起始行",
			Kind:    FieldInt,
			Hint:    "开始读取的行号，从 1 开始",
			Default: 1,
		},
		{
			Key:   "comment",
			Label: "注释符",
			Kind:  FieldText,
			Hint:  "注释字符，只支持单个字符",
		},
		{
			Key:     "compress",
			Label:   "压缩方式",
			Kind:    FieldSelect,
			Options: fileCompressOptions,
			Hint:    "CSV 文件的压缩方式",
			Default: "none",
		},
	}
}

// csvWriterTailFields returns the remaining fields of the CSV writer.
func csvWriterTailFields() []Field {
	return []Field{
		{
			Key:     "encoding",
			Label:   "编码",
			Kind:    FieldSelect,
			Options: fileEncodingOptions,
			Hint:    "CSV 文件的编码",
			Default: "utf-8",
		},
		{
			Key:     "delimiter",
			Label:   "分隔符",
			Kind:    FieldText,
			Hint:    "列分隔符，只支持单个字符",
			Default: ",",
		},
		{
			Key:   "nullFormat",
			Label: "空值表示",
			Kind:  FieldText,
			Hint:  "表示空值的字符串，如 \\N",
		},
		{
			Key:     "hasHeader",
			Label:   "是否写表头",
			Kind:    FieldBool,
			Hint:    "是否为 CSV 文件写入表头",
			Default: false,
		},
		{
			Key:   "header",
			Label: "表头列名",
			Kind:  FieldColumns,
			Hint:  "写入的表头列名列表，仅在是否写表头为 true 时生效",
		},
		{
			Key:     "compress",
			Label:   "压缩方式",
			Kind:    FieldSelect,
			Options: fileCompressOptions,
			Hint:    "CSV 文件的压缩方式",
			Default: "none",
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
	}
}

// xlsxReaderTailFields returns the remaining fields of the Excel reader.
func xlsxReaderTailFields() []Field {
	return []Field{
		{
			Key:   "nullFormat",
			Label: "空值表示",
			Kind:  FieldText,
			Hint:  "表示空值的字符串，如 \\N",
		},
		{
			Key:     "startRow",
			Label:   "起始行",
			Kind:    FieldInt,
			Hint:    "开始读取的行号，从 1 开始",
			Default: 1,
		},
	}
}

// xlsxWriterTailFields returns the remaining fields of the Excel writer.
func xlsxWriterTailFields() []Field {
	return []Field{
		{
			Key:   "nullFormat",
			Label: "空值表示",
			Kind:  FieldText,
			Hint:  "表示空值的字符串，如 \\N",
		},
		{
			Key:     "hasHeader",
			Label:   "是否写表头",
			Kind:    FieldBool,
			Hint:    "是否为 Excel 文件写入表头",
			Default: false,
		},
		{
			Key:   "header",
			Label: "表头列名",
			Kind:  FieldColumns,
			Hint:  "写入的表头列名列表，仅在是否写表头为 true 时生效",
		},
		{
			Key:     "sheetRow",
			Label:   "每表行数",
			Kind:    FieldInt,
			Hint:    "单个工作表的最大行数，最大为 1048576",
			Default: 1048576,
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
	}
}
