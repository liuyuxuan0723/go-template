# 架构约定

## 模块职责

| 路径 | 职责 |
| --- | --- |
| `main.go`、`cmd/` | 进程入口、Cobra 参数、信号监听 |
| `internal/app/` | Wire 装配、HTTP Server、优雅退出 |
| `internal/config/` | 读取和校验 YAML、环境变量覆盖、初始化全局 zerolog |
| `internal/observability/` | 封装独立的 Prometheus HTTP server，初始化 OTLP 追踪并管理导出生命周期 |
| `internal/controller/` | Gin 路由、参数解析、泛型响应、DTO 和 Swagger 注释 |
| `internal/usecase/<module>/` | 模块对外的 `Interface`、`Service`、业务规则和流程 |
| `internal/repo/` | 平铺的仓储接口、具体查询与连接管理 |
| `internal/entity/` | 实体和实体注册，`dal/` 存放版本化 SQL，`gen/` 存放 GORM Gen 产物 |
| `internal/errors/` | 公共错误声明与边界错误转换 |
| `pkg/` | 通过接口暴露的第三方服务适配器，实现选项与具体实现放在一起 |
| `hack/` | 查询、迁移和 Swagger 的开发脚本 |

## 依赖方向

```text
main → cmd → app
app → config / observability / controller / usecase / repo
controller → usecase 模块的 Interface
usecase → repo 的仓储契约 / entity
repo 的实现 → entity / GORM Gen
```

`repo` 的接口和实现位于同一个包。用例依赖仓储契约，由装配入口选择实现，测试可在构造时替换。实体的 GORM 标签供生成器读取，实体类型没有 ORM 包导入。

## 模块实现

- controller 在 `router.go` 的 `Handler` 聚合具体控制器并注册路由。通用参数解析、请求日志、异常恢复和响应函数集中在 `shared.go`。每个 API handler 同步维护 Swagger 注释。
- usecase 按业务模块组织。模块接口表达业务动作，校验、标准化和业务状态变化由 `Service` 管理。
- `repo.Interface[T, ID]` 提供 `Create`、`Get`、`Update` 和 `Delete`。模块自行声明带筛选条件的 `Find` 并复用 `repo.PageParams` 与 `repo.Page[T]`。查询用 GORM Gen，跨语句写入用事务。
- 业务模块在自己的 `metrics.go` 定义指标并注册到 Prometheus 默认全局 registry，在业务执行边界记录。Prometheus 抓取与 OTLP 初始化集中在 `internal/observability`。
- 入口装配放在 `internal/app/wire.go`。仓储、usecase 或第三方适配器提供必要的 provider set。第三方适配器只有被业务模块使用时才进入应用依赖图。
