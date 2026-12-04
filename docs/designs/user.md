# User 模块

注册时去掉姓名首尾空白，将邮箱转为小写，状态设为 `active`。邮箱由数据库唯一索引约束。资料更新只写姓名和邮箱。状态可在 `active` 和 `suspended` 之间切换，重复设置同一状态保留原更新时间。

| 接口 | 行为 | 成功状态 |
| --- | --- | --- |
| `POST /api/v1/users` | 注册用户 | 201 |
| `GET /api/v1/users/{id}` | 读取资料 | 200 |
| `GET /api/v1/users` | 按条件查找用户 | 200 |
| `PUT /api/v1/users/{id}` | 替换姓名和邮箱 | 200 |
| `PATCH /api/v1/users/{id}/status` | 设定用户状态 | 200 |
| `DELETE /api/v1/users/{id}` | 删除用户 | 204 |

查找支持 `name`、`email` 和 `status` 精确匹配，可组合使用。结果按 ID 升序，`page` 默认 1，`page_size` 默认 20、最大 100。响应中 `total` 是筛选后的总数。

响应使用 `controller.Response[T]`。成功响应包含 `code` 和 `data`，错误响应包含 `code` 和 `message`。删除成功返回空响应体。非法输入返回 400，记录缺失返回 404，冲突返回 409。

[Swagger 定义](../api/swagger.yaml)
