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

package conn

import (
	// The database dialects register themselves when their package is
	// imported, so the data sources can open a connection.
	_ "github.com/Breeze0806/go-etl/storage/database/dm"
	_ "github.com/Breeze0806/go-etl/storage/database/mysql"
	_ "github.com/Breeze0806/go-etl/storage/database/oracle"
	_ "github.com/Breeze0806/go-etl/storage/database/postgres"
	_ "github.com/Breeze0806/go-etl/storage/database/sqlite3"
	_ "github.com/Breeze0806/go-etl/storage/database/sqlserver"
)
