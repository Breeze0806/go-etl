# go-etl 桌面管理界面

用 [MyGo](https://github.com/egoist/mygo) 原生 UI 给 go-etl 做的桌面管理界面：
配置数据源、配置同步任务、单次或批量执行同步、查看运行记录。

界面是纯 Go 写的，没有 HTML、没有 JavaScript、不需要前端构建。

## 功能

| 页面 | 功能 |
| --- | --- |
| 数据源 | 新建/编辑/删除数据源（MySQL、PostgreSQL、Oracle、DB2、SQL Server、SQLite3、达梦、CSV、Excel）、测试连接 |
| 同步配置 | 单次同步任务：选源/目标数据源，按插件的参数 schema 生成表单，运行任务 |
| 批量同步 | 一组「源表 → 目标表」：表格内直接编辑，CSV 导入导出，可导出成 go-etl CLI 能读的格式，逐项运行 |
| 运行记录 | 历史运行列表、每个表对的明细、日志 |

## 环境要求

* **Go 1.27.3 或更高** —— MyGo 要求。本模块是独立的 Go module，不影响仓库主模块（它仍然是 go 1.20）。
* Linux 上原生 UI 需要 **GTK 3**；Webview 模式还需要 WebKitGTK 4.1（本项目用的是原生 UI）。
* 构建前要先在仓库根目录执行 `go generate ./...`，它生成 reader/writer 插件的注册代码
  （这些文件在 `.gitignore` 里）。没有装 DB2 的 ODBC 驱动时，用 `IGNORE_PACKAGES=db2` 跳过它。

## 构建与运行

```bash
# 生成插件注册代码并构建界面
make ui

# 运行
./release/bin/go-etl-ui
```

或者手动：

```bash
cd cmd/etlui
go build -o ../../release/bin/go-etl-ui .
../../release/bin/go-etl-ui
```

`make ui` 默认跳过 DB2 插件（`IGNORE_PACKAGES=db2`），因为它需要 DB2 的 ODBC 驱动。
要用 DB2 就显式指定：

```bash
IGNORE_PACKAGES= make ui
```

用 Go 1.21 及以上的工具链执行 `make ui` 时，go 命令会补全仓库根模块的依赖图，
这和 `make dependencies` 一样会改动根目录的 `go.mod`（`go 1.20` → `go 1.21`）。
仓库本身仍然可以用 Go 1.20 构建。

配置与运行记录默认存在 `~/.config/go-etl/ui.db`（SQLite），日志在 `~/.config/go-etl/logs`。
用环境变量 `GO_ETL_UI_DB` 可以改数据库位置。

## 目录结构

```
cmd/etlui/
├── main.go            窗口与启动
├── app.go             全部页面共享的状态、路由、侧边栏
├── uiform.go          按插件 schema 生成参数表单的公共组件
├── gtkfix.go          修复某些系统上 GSettings schema 缺失导致 GTK 崩溃的问题
├── page_datasource.go 数据源页面
├── page_job.go        单次同步页面
├── page_batch.go      批量同步页面
├── page_batch_dialog.go 批量同步的编辑弹窗
├── page_run.go        运行记录页面
├── config/            配置模型、插件参数 schema、CSV/JSON/YAML 导入导出
├── store/             SQLite 持久化
├── runner/            调用 go-etl 引擎执行同步
└── conn/              连接测试
```

## 界面结构

左边是四个页面的导航，右边是内容。

* **数据源** —— 表格列出数据源，工具栏有新建、编辑、删除、测试连接。
  新建/编辑用弹窗，弹窗里的字段随数据源类型变化：文件类型只问文件路径，
  数据库类型问主机、端口、用户名、密码、数据库和 Schema。
* **同步配置** —— 表格列出同步任务。编辑弹窗分成四个标签页：
  基本（名称和两个数据源）、源端参数、目标端参数、速度。
  参数表单是**按插件的参数 schema 自动生成**的，换一个数据源类型，表单就跟着换。
* **批量同步** —— 表格列出批次。编辑弹窗同样分标签页，最后一个标签页是
  「批次项」：一张可以直接在单元格里输入的表格，列为源表、目标表、写入模式、
  过滤条件、列清单。批量配置也可以从 CSV 导入，导出成 CSV 或 go-etl CLI 的格式。
* **运行记录** —— 上半部分是历史运行，下半部分是选中那次的每个表对的明细和日志开头。

## 批量同步的配置格式

批量配置的**规范格式是结构化模型**（存进 SQLite，也可以导出成 JSON 或 YAML），
界面上呈现为**可直接编辑的表格**。CSV 只是**交换格式**，方便和 Excel 协作。

CSV 格式（带表头）：

```csv
source_table,target_table,write_mode,where,columns
orders,ods_orders,insert,id > 100,"id,name,amount"
customers,ods_customers,,,,*
```

* `source_table` / `target_table`：源表和目标表
* `write_mode`：写入模式，留空则用公共配置的
* `where`：过滤条件，留空则用公共配置的
* `columns`：列清单，留空表示全部列（`*`）

导入时也认 go-etl 老式的**无表头两列**格式（`源表,目标表`），所以下面这个文件能直接导入：

```csv
orders,ods_orders
customers,ods_customers
```

导出按钮提供两种：

* **导出 CSV** —— 带表头的完整格式，可以再导入回来
* **导出 CLI 兼容 CSV** —— 无表头两列，可以直接给 `go-etl -w wizard.csv` 用

## 与 go-etl 命令行的关系

界面用的是 go-etl 的引擎本身（`datax/core/job`），所以在界面里跑的任务和
`go-etl -c config.json` 跑的是同一套逻辑、同一套参数。界面保存的任务可以导出成
go-etl 的 job 配置 JSON，在命令行里跑。

## 测试

```bash
make ui-test
```

界面用 MyGo 的 `ui.Tester` 做**无窗口**测试：直接跑视图函数、模拟点击和输入、
断言界面上的文字，不需要显示器。设置 `ETLUI_SHOT_DIR` 还会把每个页面渲染成 PNG：

```bash
ETLUI_SHOT_DIR=/tmp/shots go test -run TestScreenshot ./cmd/etlui
```
