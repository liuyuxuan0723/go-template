# 质量检查

## 每次变更

1. 运行 `make test`，确保新业务分支有对应断言。
2. 运行 `make lint`，检查格式和静态分析。可用 `make check` 一次执行前两项。
3. 运行 `make build`，确认命令入口与生成代码能一起构建。

## 涉及接口或数据库时

- 更改模型、Swagger 注释或依赖关系后运行 `make generate`，检查 GORM Gen、Swagger 和 Wire 产物。
- 迁移变更先在新库验证首次应用，再对已有迁移版本验证升级和重复执行。执行 `go run ./hack/db-migrate --schema` 与 `go run ./hack/db-migrate --diff`，检查表、索引、约束和增量操作。
- HTTP 变更用实际服务验证成功、非法参数、记录缺失和唯一性冲突。检查 Swagger 中的输入、响应体和状态码。
- 涉及并发或事务时运行 `go test -race ./...`，并覆盖失败、重试及数据一致性。
