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
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// BatchFile is the portable, human readable form of a batch configuration.
//
// It keeps the parts a user edits by hand and drops the bookkeeping fields of
// the batch, so that a batch can be shared between the users of the UI.
type BatchFile struct {
	Name     string       `json:"name" yaml:"name"`
	ReaderDS int64        `json:"reader_ds" yaml:"reader_ds"`
	WriterDS int64        `json:"writer_ds" yaml:"writer_ds"`
	Reader   PluginConfig `json:"reader" yaml:"reader"`
	Writer   PluginConfig `json:"writer" yaml:"writer"`
	Setting  JobSetting   `json:"setting" yaml:"setting"`
	Items    []BatchItem  `json:"items" yaml:"items"`
}

// ExportBatchJSON writes the batch configuration as a JSON document.
func ExportBatchJSON(b BatchConfig) ([]byte, error) {
	data, err := json.MarshalIndent(batchToFile(b), "", "  ")
	if err != nil {
		return nil, fmt.Errorf("export batch json: %v", err)
	}
	return data, nil
}

// ImportBatchJSON reads a batch configuration from a JSON document.
func ImportBatchJSON(data []byte) (BatchConfig, error) {
	var f BatchFile
	if err := json.Unmarshal(data, &f); err != nil {
		return BatchConfig{}, fmt.Errorf("import batch json: %v", err)
	}
	return batchFromFile(f), nil
}

// ExportBatchYAML writes the batch configuration as a YAML document.
func ExportBatchYAML(b BatchConfig) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(batchToFile(b)); err != nil {
		return nil, fmt.Errorf("export batch yaml: %v", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("export batch yaml: %v", err)
	}
	return buf.Bytes(), nil
}

// ImportBatchYAML reads a batch configuration from a YAML document.
func ImportBatchYAML(data []byte) (BatchConfig, error) {
	var f BatchFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return BatchConfig{}, fmt.Errorf("import batch yaml: %v", err)
	}
	return batchFromFile(f), nil
}

func batchToFile(b BatchConfig) BatchFile {
	return BatchFile{
		Name:     b.Name,
		ReaderDS: b.ReaderDS,
		WriterDS: b.WriterDS,
		Reader:   b.Reader,
		Writer:   b.Writer,
		Setting:  b.Setting,
		Items:    b.Items,
	}
}

func batchFromFile(f BatchFile) BatchConfig {
	return BatchConfig{
		Name:     f.Name,
		ReaderDS: f.ReaderDS,
		WriterDS: f.WriterDS,
		Reader:   f.Reader,
		Writer:   f.Writer,
		Setting:  f.Setting,
		Items:    normalizeBatchItems(f.Items),
	}
}

func normalizeBatchItems(items []BatchItem) []BatchItem {
	if items == nil {
		return nil
	}
	out := make([]BatchItem, len(items))
	copy(out, items)
	for i := range out {
		if len(out[i].Columns) == 0 {
			out[i].Columns = nil
		}
	}
	return out
}
