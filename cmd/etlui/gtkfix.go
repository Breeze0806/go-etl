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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// xsettingsSchema is the GSettings schema that the GTK backend of MyGo reads
// the font antialiasing setting from.
const xsettingsSchema = "org.gnome.settings-daemon.plugins.xsettings"

// systemSchemaDir holds the GSettings schemas that a system installation
// provides.
const systemSchemaDir = "/usr/share/glib-2.0/schemas"

// ensureGSettingsSchemas makes sure that the GSettings schema the GTK backend
// needs is readable.
//
// Some installations, in particular the ones whose XDG_DATA_DIRS points at
// Snap directories, expose a compiled schema that misses the antialiasing
// key. The GTK backend aborts with
//
//	Settings schema 'org.gnome.settings-daemon.plugins.xsettings' does not
//	contain a key named 'antialiasing'
//
// when it reads that key. Compiling the system schemas into a private
// directory and pointing GSETTINGS_SCHEMA_DIR at it repairs the lookup.
//
// It is a no-op on a healthy installation.
func ensureGSettingsSchemas() {
	if schemaHasAntialiasing() {
		return
	}
	dir, err := compileSchemas()
	if err != nil {
		return
	}
	os.Setenv("GSETTINGS_SCHEMA_DIR", dir)
}

// schemaHasAntialiasing reports whether the installed schema exposes the
// antialiasing key.
func schemaHasAntialiasing() bool {
	out, err := exec.Command("gsettings", "list-keys", xsettingsSchema).Output()
	if err != nil {
		// Without the gsettings tool we assume the installation is fine.
		return true
	}
	return strings.Contains(string(out), "antialiasing")
}

// compileSchemas compiles the system schemas into the cache directory of the
// user and returns the directory.
func compileSchemas() (string, error) {
	entries, err := os.ReadDir(systemSchemaDir)
	if err != nil {
		return "", err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "go-etl-ui", "schemas")
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".xml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(systemSchemaDir, entry.Name()))
		if err != nil {
			continue
		}
		if err = os.WriteFile(filepath.Join(dir, entry.Name()), data, 0o644); err != nil {
			return "", err
		}
	}
	if _, err = exec.LookPath("glib-compile-schemas"); err != nil {
		return "", err
	}
	cmd := exec.Command("glib-compile-schemas", dir)
	if err = cmd.Run(); err != nil {
		return "", err
	}
	return dir, nil
}
