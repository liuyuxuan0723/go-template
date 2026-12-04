# 新增业务模块

1. 在 `internal/entity/` 定义实体并更新 `Models()`。
2. 在 `internal/repo/types.go` 定义仓储契约和筛选条件，在 `internal/repo/` 实现。
3. 在 `internal/usecase/<module>/` 定义业务接口和 Service，在同包测试中通过构造函数注入 mock。
4. 在 `internal/controller/` 实现 handler，加入 `router.go` 的路由和 Swagger 注释。
5. 更新 Wire provider，导出并审核两个数据库方言的新迁移。
6. 运行 `make generate`、`make check` 和 `make build`，补全模块设计文档。
