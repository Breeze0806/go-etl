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
	"log"
	"os"
	"path/filepath"

	"github.com/Breeze0806/go-etl/cmd/etlui/store"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	ensureGSettingsSchemas()

	dbPath, logDir, err := appPaths()
	if err != nil {
		log.Fatalf("failed to find the configuration directory: %v", err)
	}
	if err = os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("failed to create the configuration directory: %v", err)
	}
	st, err := store.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open the database: %v", err)
	}
	defer st.Close()

	a := newApp(st, logDir)
	a.reloadDataSources()
	a.reloadJobs()
	a.reloadBatches()
	a.reloadRuns()

	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "go-etl 数据同步工具",
			Width:     1180,
			Height:    760,
			MinWidth:  900,
			MinHeight: 600,
			Content:   ui.View(a.view),
		})
	})
	if err = mygo.App.Run(); err != nil {
		log.Fatalf("failed to run the application: %v", err)
	}
}

// appPaths returns the path of the database and the directory of the run
// logs.
func appPaths() (string, string, error) {
	if path := os.Getenv("GO_ETL_UI_DB"); path != "" {
		return path, filepath.Join(filepath.Dir(path), "logs"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", "", err
	}
	base := filepath.Join(dir, "go-etl")
	return filepath.Join(base, "ui.db"), filepath.Join(base, "logs"), nil
}
