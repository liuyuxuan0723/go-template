# 编码规范

## Go 代码

- 文件内按常量、变量、Go 的 `init()`、接口和结构体、导出方法、内部工具方法排列。包入口、controller handler 和模块主要能力放在导出方法区的前面。
- 各职责之间留空行。一个处理函数按参数解析、业务调用、结果处理分段，多字段结构体初始化逐行写。
- 模块的主接口放在同包的 `types.go`，命名为 `Interface`。实现专用结构和选项随实现放置。
- 命名时连同包名一起读，避免重复词。用户业务用 `user.Service`、`user.Interface` 和 `user.Profile`，举例来说，取名方法用 `user.Name()`。
- 向下传递调用方的 `context.Context`。错误归入 `internal/errors`，用 `errors.Is` / `errors.As` 判断。底层失败补充操作上下文，外部响应由 controller 统一生成。
- 生成文件通过 `make generate` 更新。提交生成物及其输入，使用 `gofmt` 格式化手写 Go 代码。

## 单元测试与 mock

- 测试和被测代码放在同包。Fake 与它实现的接口放在同一个包的 `types.go`，业务模块采用 `Fake` 加包名的命名，例如 `user.FakeUser`。仓储按实体命名，例如 `repo.FakeUserRepo`，并嵌入通用的 `repo.FakeRepo[T, ID]` 复用主键操作。测试用例放在相应的 `*_test.go`。
- 依赖声明为接口，由构造函数接收。生产环境由 Wire 注入实际实现，单测创建被测对象时才注入 mock。对每个接口方法定义同名函数字段并加 `Fn` 后缀，如 `CreateFn`。测试只为用例实际调用的方法设置实现。
- 测试用例优先覆盖业务规则、错误分支和边界。能用纯逻辑验证的行为直接调用函数。
- 示例见 [repo.FakeUserRepo](../../internal/repo/types.go) 和 [User 测试](../../internal/usecase/user/user_test.go)、[controller 测试](../../internal/controller/user_test.go)。

## Git 提交

- 每个提交聚焦一个可独立验证的改动，按 Conventional Commits 使用 `type(scope): summary`。
- 常用类型包括 `feat`、`fix`、`refactor`、`test`、`docs`、`build` 和 `chore`。例如 `feat(user): support status filtering`。
- 将模型、对应迁移和生成物一起提交。提交前执行 [质量检查](quality-checks.md)。
