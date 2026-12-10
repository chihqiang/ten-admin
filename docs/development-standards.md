# 开发规范

本文记录项目的分层、命名、注释、目录组织和提交要求，不描述具体业务规则。

具体业务约束放在对应设计文档中。

## 1. 分层

```text
core            纯能力
core/repository 数据访问
model           数据模型
logic           业务逻辑（admin/user/common）
handler         HTTP 处理器（admin/user/common）
middleware      认证、会话、权限、请求解密
route           路由注册
task            任务入口与注册
svc             基础设施初始化
```

依赖方向：

```text
main → svc
main → route
main → task
route → svc / middleware / logic / handler
task → svc / logic
middleware → svc / core
handler → logic
logic → core / core/repository
```

约束：

- `svc.ServiceContext` 只持有基础设施，不创建 Logic 和 Handler。
- `route` 负责装配 Handler 和注册路由，不写业务规则。
- `logic` 不依赖 `route` 或 `handler`。
- `handler` 不直接访问数据库。
- 核心能力不依赖具体业务模块。

## 2. 命名

### 类型

```text
ServiceContext
Handlers
Task
XxxLogic
XxxHandler
AdminRoutes
UserRoutes
CommonRoutes
```

不要使用：

```text
App
XxxService
```

### 变量

```text
handlers
core
```

`Handlers` 类型对应变量使用 `handlers`。

### 构造函数

每个 Logic / Handler 只保留一个公共构造函数：

```go
NewXxxLogic(core *svc.ServiceContext)
NewXxxHandler(...)
```

约束：

- 公共构造函数接收 `*svc.ServiceContext` 或明确的窄依赖。
- 不再提供 `NewXxxWithOptions`、`NewXxxWithLimiter` 等平行构造函数。
- 生产代码不保留小写构造器。
- 测试需要的特殊依赖放在 `_test.go` 的测试辅助中。

### 文件和类

```text
一个类一个文件
文件名与类名对应
Handler 一个领域一个文件
Route 一个结构体一个文件
测试按领域拆分
```

不要创建：

```text
utils.go
helpers.go
common.go 大杂烩
```

### 函数归属

`logic` 和 `handler` 中不保留独立的包级辅助函数。

允许：

```text
NewXxxLogic
NewXxxHandler
类型方法
```

不允许：

```text
包级 helper
包级校验函数
包级序列化函数
```

辅助逻辑应作为对应类型的方法，或放入 `core/kit`、`core/repository` 等通用层。

## 3. 注释

需要注释：

- 公开类型、公开方法
- 复杂业务规则
- 事务边界
- 幂等逻辑
- 安全校验
- 状态流转
- 并发和生命周期

不需要：

```go
// 设置 name
name = value
```

包注释只描述当前职责，不保留历史迁移说明。

## 4. 不为减少代码而抽象

不要为了缩短文件而创建：

- 一次性 helper
- 只有一个调用方的方法
- 把简单表达式包装成函数
- 泛型参数只使用一次的抽象

只有在以下情况才抽独立函数：

- 被多处复用
- 有明确语义
- 需要独立测试
- 需要隔离副作用

## 5. 核心能力

`core` 只放与业务无关的能力。

数据访问放到：

```text
core/repository
```

`core` 其他目录不直接操作数据库。

`core/repository` 可以依赖：

```text
gorm
model
Redis
```

但不能包含 HTTP 逻辑和业务编排。

不要放：

```text
具体业务模型
具体授权流程
具体页面
```

业务类型和流程放在对应的 `logic` 模块。

## 6. 业务模块边界

业务模块按调用方组织：

```text
logic/admin/
logic/user/
logic/common/
handler/admin/
handler/user/
handler/common/
```

约束：

- 新增业务是新增模块，不在核心逻辑里堆业务分支。
- 模块直接编译进主程序，不需要运行时加载机制。
- 跨模块协作通过明确函数或依赖完成。
- 不共享全局可变状态。
- `common` 只放真正两端共用的能力，不能把 admin/user 方法混在一起。

## 7. 数据库

- 核心表统一使用 `ten_` 前缀。
- 表结构变更优先合并到初始迁移。
- 开发阶段允许删库重建。
- 不依赖数据库默认值处理业务零值。
- 金额统一使用 `int64`，单位分。
- 多值配置优先使用关联表，避免超长字符串和无法查询。

## 8. 前端

`www`：

- 浅色科技风
- 用户中心使用常规网站布局
- 成功/失败提示统一使用 Toast
- 弹窗使用 `Modal`
- 页面状态放 Pinia，不在多个组件重复请求同一配置

`web`：

- 列表页统一 `ListPage` / `PageHeader`
- 请求逻辑统一放 `web/api/`
- 公共服务端状态使用 React Query
- 不在组件内重复维护可派生的配置状态

## 9. 测试

后端：

```bash
gofmt -l .
go vet ./...
go test ./...
```

前端：

```bash
cd web && pnpm typecheck && pnpm lint && pnpm build
cd www && pnpm typecheck && pnpm build
```

测试至少覆盖：

- 正常链路
- 权限失败
- 状态流转
- 幂等
- 并发边界
- 过期和撤销
- 空数据

## 10. 文档

架构调整后同步更新：

```text
docs/README.md
docs/development-standards.md
```

具体业务规则写在独立设计文档：

```text
docs/payment-design.md
docs/request-crypt-design.md
```

## 11. 禁止事项

- 不在 `route` 里写业务逻辑。
- 不在 `handler` 里直接查数据库。
- 不把具体业务字段放进通用 token 或通用限流器。
- 不为一次性需求增加全局依赖字段。
- 不保留临时调试代码、假渠道、占位按钮。
- 不提交未通过 `typecheck`、`build` 或 `go vet` 的代码。
