# 0001 数据库与迁移

默认使用 SQLite，便于从模板启动和测试。服务也可通过配置连接 MySQL。每个版本的正向 SQL 分别放在 `internal/entity/dal/sqlite` 和 `internal/entity/dal/mysql`，版本号保持一致，由 Goose 记录应用状态。

实体定义在 `internal/entity`。`hack/sql-gen` 根据 `entity.Models()` 生成查询代码。`hack/db-migrate` 从同一组模型生成全量 DDL，以历史迁移重放后的结构为基线生成 diff。

增量 SQL 需要在提交前核对数据兼容性。列重命名、数据回填和 SQLite 重建表应按业务含义审核。MySQL 的 DDL 会隐式提交，涉及多步 DDL 的迁移应检查失败重试行为。
