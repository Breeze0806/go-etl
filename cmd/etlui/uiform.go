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
	"strconv"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	"github.com/egoist/mygo/ui"
)

// paramValues holds the editable values of the parameters of a plugin.
//
// The values are kept in pointers, because the input widgets of MyGo write
// into the pointer they are given.
type paramValues struct {
	texts map[string]*string
	flags map[string]*bool
}

// newParamValues creates an empty set of values.
func newParamValues() *paramValues {
	return &paramValues{
		texts: map[string]*string{},
		flags: map[string]*bool{},
	}
}

// text returns the string of a field, creating it when needed.
func (p *paramValues) text(key string, def string) *string {
	value, ok := p.texts[key]
	if !ok {
		text := def
		value = &text
		p.texts[key] = value
	}
	return value
}

// flag returns the boolean of a field, creating it when needed.
func (p *paramValues) flag(key string, def bool) *bool {
	value, ok := p.flags[key]
	if !ok {
		flag := def
		value = &flag
		p.flags[key] = value
	}
	return value
}

// load fills the values that are not set yet from the plugin parameter.
func (p *paramValues) load(schema config.PluginSchema, param map[string]any) {
	for _, field := range schema.Fields {
		if field.Kind == config.FieldBool {
			p.flag(field.Key, config.GetBool(param, field.Key))
			continue
		}
		if _, ok := p.texts[field.Key]; ok {
			continue
		}
		value, ok := config.GetParam(param, field.Key)
		if !ok {
			p.text(field.Key, defaultText(field))
			continue
		}
		p.text(field.Key, formatValue(value))
	}
}

// apply writes the values back into the plugin parameter.
func (p *paramValues) apply(schema config.PluginSchema, param map[string]any) {
	for _, field := range schema.Fields {
		switch field.Kind {
		case config.FieldBool:
			config.SetParam(param, field.Key, *p.flag(field.Key, false))
		case config.FieldColumns:
			config.SetStringList(param, field.Key, config.ParseColumnList(*p.text(field.Key, "")))
		case config.FieldInt:
			number, _ := strconv.Atoi(trimSpace(*p.text(field.Key, "")))
			config.SetParam(param, field.Key, number)
		case config.FieldFloat:
			number, _ := strconv.ParseFloat(trimSpace(*p.text(field.Key, "")), 64)
			config.SetParam(param, field.Key, number)
		default:
			config.SetParam(param, field.Key, *p.text(field.Key, ""))
		}
	}
}

// defaultText returns the default value of a field as text.
func defaultText(field config.Field) string {
	if field.Default == nil {
		return ""
	}
	return formatValue(field.Default)
}

// formatValue renders a parameter value as text.
func formatValue(value any) string {
	switch t := value.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case []string:
		return config.FormatColumnList(t)
	case []any:
		parts := make([]string, 0, len(t))
		for _, item := range t {
			parts = append(parts, formatValue(item))
		}
		return config.FormatColumnList(parts)
	case float64:
		if t == float64(int64(t)) {
			return strconv.FormatInt(int64(t), 10)
		}
		return strconv.FormatFloat(t, 'f', -1, 64)
	}
	return ""
}

// trimSpace removes the spaces around a string.
func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && isSpace(s[start]) {
		start++
	}
	for end > start && isSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func isSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// pluginFor returns the plugin name and the default parameter of a data
// source type for the given role.
//
// The role is either "reader" or "writer".
func pluginFor(dsType config.DataSourceType, role string) (string, map[string]any, bool) {
	var schema config.PluginSchema
	var ok bool
	if role == "writer" {
		schema, ok = config.WriterSchema(dsType)
	} else {
		schema, ok = config.ReaderSchema(dsType)
	}
	if !ok {
		return "", map[string]any{}, false
	}
	return schema.PluginName, config.DefaultParameter(schema), true
}

// paramEditor renders the fields of a plugin schema and keeps the plugin
// parameter in sync with them.
func paramEditor(c *ui.Context, schema config.PluginSchema, param map[string]any, values *paramValues) {
	values.load(schema, param)
	ui.Form(c, func() {
		for _, field := range schema.Fields {
			field := field
			if field.Kind == config.FieldBool {
				if ui.Checkbox(c, values.flag(field.Key, false), field.Label).Changed() {
					values.apply(schema, param)
				}
				continue
			}
			ui.Field(c, field.Label, func() {
				switch field.Kind {
				case config.FieldSelect:
					options := field.Options
					if len(options) == 0 {
						options = []string{}
					}
					if ui.Select(c, values.text(field.Key, defaultText(field)), options).Changed() {
						values.apply(schema, param)
					}
				case config.FieldPassword:
					if ui.TextInput(c, values.text(field.Key, defaultText(field))).Password().Changed() {
						values.apply(schema, param)
					}
				default:
					if ui.TextInput(c, values.text(field.Key, defaultText(field))).Changed() {
						values.apply(schema, param)
					}
				}
			}).Description(field.Hint)
		}
	})
}
