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
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
)

// BatchCSVHeader is the header row of the batch CSV interchange format.
var BatchCSVHeader = []string{"source_table", "target_table", "write_mode", "where", "columns"}

// ExportBatchCSV writes the items of a batch as CSV with a header row.
//
// The columns of an item are written as one comma separated cell, the empty
// write mode, filter condition and column list stay empty cells.
func ExportBatchCSV(items []BatchItem) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(BatchCSVHeader); err != nil {
		return nil, fmt.Errorf("export batch csv: write header: %v", err)
	}
	for _, item := range items {
		row := []string{
			item.Source,
			item.Target,
			item.WriteMode,
			item.Where,
			FormatColumnList(item.Columns),
		}
		if err := w.Write(row); err != nil {
			return nil, fmt.Errorf("export batch csv: write row %v: %v", item.Source, err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("export batch csv: flush: %v", err)
	}
	return buf.Bytes(), nil
}

// ExportBatchLegacyCSV writes the items in the legacy go-etl wizard format:
// no header row, exactly two columns (source, target).
func ExportBatchLegacyCSV(items []BatchItem) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	for _, item := range items {
		if err := w.Write([]string{item.Source, item.Target}); err != nil {
			return nil, fmt.Errorf("export legacy batch csv: write row %v: %v", item.Source, err)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("export legacy batch csv: flush: %v", err)
	}
	return buf.Bytes(), nil
}

// ImportBatchCSV parses a batch CSV.
//
// It accepts the header row of BatchCSVHeader, which is skipped when it is
// present, and also the legacy go-etl wizard format, which has no header row
// and exactly two columns (source, target). The legacy format is detected when
// the file has no header row and every row has exactly two columns.
func ImportBatchCSV(data []byte) ([]BatchItem, error) {
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("import batch csv: %v", err)
	}
	if len(records) == 0 {
		return []BatchItem{}, nil
	}
	if isBatchCSVHeader(records[0]) {
		switch len(records[0]) {
		case len(BatchCSVHeader):
			return parseBatchCSVRecords(records[1:])
		case 2:
			return parseLegacyBatchRecords(records[1:])
		default:
			return nil, fmt.Errorf("import batch csv: unknown header row %v", records[0])
		}
	}
	if allLegacyRecords(records) {
		return parseLegacyBatchRecords(records)
	}
	return nil, fmt.Errorf("import batch csv: the file has no header row and its rows are not two columns")
}

// isBatchCSVHeader reports whether the record is the header row of the batch
// CSV interchange format.
func isBatchCSVHeader(record []string) bool {
	return len(record) > 0 && strings.TrimSpace(record[0]) == BatchCSVHeader[0]
}

// allLegacyRecords reports whether every record has exactly two columns.
func allLegacyRecords(records [][]string) bool {
	for _, record := range records {
		if len(record) != 2 {
			return false
		}
	}
	return true
}

// parseBatchCSVRecords parses the rows of the batch CSV interchange format.
func parseBatchCSVRecords(records [][]string) ([]BatchItem, error) {
	items := make([]BatchItem, 0, len(records))
	for i, record := range records {
		if len(record) != len(BatchCSVHeader) {
			return nil, fmt.Errorf("import batch csv: line %v has %v columns, want %v",
				i+2, len(record), len(BatchCSVHeader))
		}
		items = append(items, BatchItem{
			Source:    record[0],
			Target:    record[1],
			WriteMode: record[2],
			Where:     record[3],
			Columns:   parseBatchColumns(record[4]),
		})
	}
	return items, nil
}

// parseLegacyBatchRecords parses the rows of the legacy go-etl wizard format.
func parseLegacyBatchRecords(records [][]string) ([]BatchItem, error) {
	items := make([]BatchItem, 0, len(records))
	for i, record := range records {
		if len(record) != 2 {
			return nil, fmt.Errorf("import batch csv: line %v has %v columns, the legacy format has 2 columns",
				i+2, len(record))
		}
		items = append(items, BatchItem{
			Source: record[0],
			Target: record[1],
		})
	}
	return items, nil
}

// parseBatchColumns reads the column list of a batch row.
func parseBatchColumns(cell string) []string {
	columns := ParseColumnList(cell)
	if len(columns) == 0 {
		return nil
	}
	return columns
}
