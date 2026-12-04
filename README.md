# Go Template

整洁架构的 Go HTTP 服务模板，内置 User 模块、数据库迁移和 Swagger。

## 快速启动

需要 Go 1.26.10 或更新版本。

```sh
make run
```

默认在当前目录使用 SQLite 文件 `go-template.db`。首次启动会应用待执行迁移。

- 健康检查 [localhost:8080/healthz](http://localhost:8080/healthz)
- Swagger UI [localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)
- User API [docs/designs/user.md](docs/designs/user.md)

```sh
curl -X POST http://localhost:8080/api/v1/users \
  -H 'Content-Type: application/json' \
  -d '{"name":"Alice","email":"alice@example.com"}'

curl 'http://localhost:8080/api/v1/users?status=active&page=1&page_size=20'
```

## 指标与调用链

Prometheus 使用独立监听端口，默认通过 `GET http://localhost:9464/metrics` 抓取。可用 `metrics.port` 或 `GO_TEMPLATE_METRICS_PORT` 修改端口。User 操作计数为 `go_template_user_operations_total`，耗时直方图为 `go_template_user_operation_duration_seconds`，按操作和结果聚合。

```sh
curl http://localhost:9464/metrics

GO_TEMPLATE_TELEMETRY_TRACE_ENDPOINT=http://127.0.0.1:4318/v1/traces make run
```

API 请求接受 W3C `traceparent`，并在响应和请求日志中提供同一个追踪 ID。配置 OTLP/HTTP 地址后，服务会导出 HTTP、User 用例和 User 仓储 span。用 `GO_TEMPLATE_TELEMETRY_TRACE_SAMPLE_RATIO` 设置新链路的采样比例，范围为 0 到 1，默认 1。用 `GO_TEMPLATE_TELEMETRY_SERVICE_NAME` 设置上报的服务名，默认 `go-template`。已有链路沿用父 span 的采样决定。OTLP 上报超时由 `telemetry.trace_export_timeout` 或 `GO_TEMPLATE_TELEMETRY_TRACE_EXPORT_TIMEOUT` 设置，默认 `5s`。

## 开发命令

| 命令 | 用途 |
| --- | --- |
| `make build` | 构建 `bin/go-template` |
| `make run CONFIG=config.yaml` | 应用待执行迁移并运行服务 |
| `make test` | 运行所有 Go 测试 |
| `make lint` | 运行 golangci-lint |
| `make check` | 运行测试和 lint |
| `make generate` | 重新生成 GORM 查询、Swagger 和 Wire |
| `make sql-gen`、`make swagger`、`make wire` | 按需执行单项生成 |
| `make db-migrate DIALECT=mysql` | 导出 MySQL 已提交的正向迁移 SQL |

## 配置与迁移

Viper 从 `config.yaml` 读取配置。环境变量使用 `GO_TEMPLATE_` 前缀，层级以 `_` 分隔，例如 `GO_TEMPLATE_HTTP_ADDRESS=:9090`。日志由 `internal/config` 初始化，按 `log.level` 输出到 stderr。

切换到 MySQL 8.0.16 或更新版本时，先创建应用数据库，再设置相应环境变量。MySQL DSN 使用 `parseTime=true` 和 `loc=UTC`。

```sh
export GO_TEMPLATE_DATABASE_DRIVER=mysql
export GO_TEMPLATE_DATABASE_DSN='app:password@tcp(127.0.0.1:3306)/go_template?parseTime=true&loc=UTC&timeout=5s'
make run
```

从项目根目录运行以下命令。SQL 导出结果写入 stdout。

```sh
go run ./hack/db-migrate --schema --dialect sqlite
go run ./hack/db-migrate --schema --dialect mysql
go run ./hack/db-migrate --diff --dialect sqlite
GO_TEMPLATE_DIFF_DSN='app:password@tcp(127.0.0.1:3306)/schema_scratch?timeout=5s' \
  go run ./hack/db-migrate --diff --dialect mysql
go run ./hack/db-migrate --apply --config config.yaml
```

`--schema` 导出当前所有实体的完整建表 SQL。`--diff` 重放已提交迁移，再输出迁移基线到当前模型的增量 SQL。SQLite 使用临时内存数据库。MySQL 使用显式传入的独立空库，并在结束时恢复为空库。将审核后的增量 SQL 写入两个方言的同版本迁移文件，再用 `--apply` 执行。
