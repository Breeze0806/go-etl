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
	"strconv"
	"strings"
)

// SplitPath splits a dotted parameter path into its segments.
func SplitPath(path string) []string {
	if path == "" {
		return nil
	}
	return strings.Split(path, ".")
}

// GetParam reads the value of a dotted path from a plugin parameter.
//
// It returns the value and whether the path exists.
func GetParam(param map[string]any, path string) (any, bool) {
	segs := SplitPath(path)
	if len(segs) == 0 {
		return nil, false
	}
	var cur any = param
	for _, seg := range segs {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[seg]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

// SetParam writes a value at a dotted path of a plugin parameter.
//
// Missing intermediate maps are created.
func SetParam(param map[string]any, path string, value any) {
	segs := SplitPath(path)
	if len(segs) == 0 {
		return
	}
	cur := param
	for _, seg := range segs[:len(segs)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[seg] = next
		}
		cur = next
	}
	cur[segs[len(segs)-1]] = value
}

// DelParam removes the value at a dotted path of a plugin parameter.
func DelParam(param map[string]any, path string) {
	segs := SplitPath(path)
	if len(segs) == 0 {
		return
	}
	cur := param
	for _, seg := range segs[:len(segs)-1] {
		next, ok := cur[seg].(map[string]any)
		if !ok {
			return
		}
		cur = next
	}
	delete(cur, segs[len(segs)-1])
}

// GetString reads a string at a dotted path, or the empty string.
func GetString(param map[string]any, path string) string {
	v, ok := GetParam(param, path)
	if !ok {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	}
	return ""
}

// GetInt reads an integer at a dotted path, or zero.
func GetInt(param map[string]any, path string) int {
	v, ok := GetParam(param, path)
	if !ok {
		return 0
	}
	switch t := v.(type) {
	case int:
		return t
	case int32:
		return int(t)
	case int64:
		return int(t)
	case float32:
		return int(t)
	case float64:
		return int(t)
	case string:
		n, err := strconv.Atoi(t)
		if err != nil {
			return 0
		}
		return n
	}
	return 0
}

// GetBool reads a boolean at a dotted path, or false.
func GetBool(param map[string]any, path string) bool {
	v, ok := GetParam(param, path)
	if !ok {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		b, err := strconv.ParseBool(t)
		if err != nil {
			return false
		}
		return b
	}
	return false
}

// GetStringList reads a list of strings at a dotted path.
//
// A list of maps is not supported, the caller uses GetParam for those.
func GetStringList(param map[string]any, path string) []string {
	v, ok := GetParam(param, path)
	if !ok {
		return nil
	}
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok {
				out = append(out, s)
				continue
			}
			out = append(out, "")
		}
		return out
	}
	return nil
}

// SetStringList writes a list of strings at a dotted path.
func SetStringList(param map[string]any, path string, list []string) {
	values := make([]any, 0, len(list))
	for _, s := range list {
		values = append(values, s)
	}
	SetParam(param, path, values)
}

// CloneParam returns a deep copy of a plugin parameter.
func CloneParam(param map[string]any) map[string]any {
	if param == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(param))
	for k, v := range param {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(v any) any {
	switch t := v.(type) {
	case map[string]any:
		return CloneParam(t)
	case []any:
		out := make([]any, len(t))
		for i, item := range t {
			out[i] = cloneValue(item)
		}
		return out
	case []string:
		out := make([]string, len(t))
		copy(out, t)
		return out
	}
	return v
}
