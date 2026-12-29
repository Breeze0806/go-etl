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

// Package conn tests the connections of the data sources.
package conn

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Breeze0806/go-etl/cmd/etlui/config"
	etlconfig "github.com/Breeze0806/go-etl/config"
	"github.com/Breeze0806/go-etl/storage/database"
)

// TestConnection opens the data source and pings it.
func TestConnection(ctx context.Context, ds *config.DataSource) error {
	if ds == nil {
		return errors.New("data source is nil")
	}
	if ds.Type.IsFile() {
		return errors.New("file data sources have no connection to test")
	}
	dw, err := open(ds)
	if err != nil {
		return fmt.Errorf("open %s %s:%d: %w", ds.Type, ds.Host, ds.Port, err)
	}
	defer dw.Close()

	timeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err = dw.PingContext(timeout); err != nil {
		return fmt.Errorf("ping %s %s:%d: %w", ds.Type, ds.Host, ds.Port, err)
	}
	return nil
}

// open opens the database of the data source.
func open(ds *config.DataSource) (*database.DBWrapper, error) {
	conf, err := etlconfig.NewJSONFromString(sourceConfig(ds))
	if err != nil {
		return nil, err
	}
	return database.Open(string(ds.Type), conf)
}

// sourceConfig builds the source configuration the go-etl database layer
// expects.
func sourceConfig(ds *config.DataSource) string {
	if ds.Type == config.DataSourceSQLite3 {
		return fmt.Sprintf(`{"url":%q}`, ds.FilePath)
	}
	return fmt.Sprintf(`{"url":%q,"username":%q,"password":%q}`,
		ds.ConnectionURL(), ds.Username, ds.Password)
}
