# SSO 集成说明

## 合并新版后的配置

在 Kong 认证成功后，清除客户端的同名头，再转发由 Kong 生成的 `userinfo`。网关继续独占应用入口，并转发浏览器的 `Origin` 或 `Referer`。

```env
USERINFO_AUTO_LOGIN_ENABLED=true
USERINFO_TRUSTED_KONG_PEERS=192.0.2.10
USERINFO_AUTO_REGISTER_ENABLED=true
USERINFO_HEADER_NAME=userinfo
USERINFO_OIDC_PREFIX=gateway:
SESSION_COOKIE_SECURE=true
SESSION_COOKIE_TRUSTED_URL=https://new-api.example.com
```

将示例 IP 和域名换成部署值。信任列表填写 New API 直接连接到的 Kong 地址，支持逗号分隔的 IP 或 CIDR，应用忽略转发头里声明的来源地址。使用 TLS 保护网关到应用的连接，或将这段连接隔离在受控私网中。

首次打开已初始化的控制台时，浏览器调用 `POST /api/user/login/kong`。服务端按 `gateway:<userId>` 复用已有绑定，或按配置创建普通用户。需要额外认证的账号会进入新版验证流程，验证通过后才建立会话。新注册用户的邮箱需走应用的验证流程，已有账号也只按已绑定的外部 ID 匹配。请为常规 OIDC 的 subject 保留网关前缀命名空间。

## 修改与验证记录

- 新增 `POST /api/user/login/kong`。服务端检查浏览器来源和直连 Kong 地址，按外部用户 ID 查找已绑定账号，再交给新版认证流程签发会话或发起二次验证。
- 恢复控制台首次打开时的自动注册与登录。新用户以普通角色创建，邮箱仍需单独验证。原有 Kong 绑定继续使用，常规 OIDC 登录保留独立的 subject 命名空间。
- 在 Docker 镜像 `new-api:kong-sso-20261202` 上，用 SQLite 3.50.4、MySQL 8.4.13 和 PostgreSQL 16.15 验证了自动注册、登录、读取个人资料和重启后复用账号。使用模拟网关请求，真实 Kong 部署尚未联调。
- 跑过前端类型检查和变更文件的 lint，以及后端来源校验、二次验证、挑战过期与重放回归测试。认证与会话验证参考 OWASP ASVS 5.0.0 的 6.1.3、7.2.1 和 7.2.4。[认证要求](https://github.com/OWASP/ASVS/blob/v5.0.0/5.0/en/0x15-V6-Authentication.md) · [会话要求](https://github.com/OWASP/ASVS/blob/v5.0.0/5.0/en/0x16-V7-Session-Management.md)

以下为旧分支的历史记录，其中间件路径和请求方式仅适用于旧分支。

本文档说明本次在 `new-api` 上新增的基于网关 `userinfo` 请求头的单点登录集成方式，包括：

- 本地代码改动点
- 配置方式
- 使用方法
- 测试方法
- 已知限制与注意事项

## 1. 需求背景

项目部署在 Kong 网关后面。

网关会先判断用户是否已登录：

- 如果未登录，请求不会进入 `new-api`
- 如果已登录，网关会把当前登录用户信息放到请求头 `userinfo` 中，再转发给 `new-api`

本次改造目标：

- 当请求进入 `new-api` 时，如果 `userinfo` 头存在，且当前系统 session 未登录
- 则自动识别当前用户
- 如果用户不存在，自动注册
- 如果用户存在，自动登录
- 尽量低入侵，减少后续合并上游 `new-api` 新版本时的冲突

## 2. 本次实现概述

实现方式采用全局中间件，尽量不改原有控制器和业务流程。

请求进入后流程如下：

1. 先检查当前 session 中是否已经登录
2. 如果已登录，则直接复用现有登录态
3. 如果未登录，则读取请求头 `userinfo`
4. 解析 `userinfo` 中的用户信息
5. 先按外部唯一标识查找用户
6. 找不到则尝试按邮箱、用户名匹配已有用户
7. 仍找不到则自动注册新用户
8. 自动写入 session，完成登录
9. 同时补写 `New-Api-User` 请求头，兼容项目原有 `UserAuth` 鉴权逻辑

## 3. 代码改动位置

### 3.1 新增文件

- `middleware/userinfo_auto_login.go`
  - 核心 SSO 自动登录中间件
  - 负责解析 `userinfo`、查用户、自动注册、自动写 session

- `service/user_session.go`
  - 抽取公共 session 写入逻辑
  - 避免重复修改多个登录入口

### 3.2 修改文件

- `main.go`
  - 在全局 session 中间件后挂载 `middleware.UserInfoAutoLogin()`

- `controller/user.go`
  - 原有 `setupLogin()` 改为复用 `service.SetupUserSession()`

- `common/constants.go`
  - 增加 SSO 相关配置项

- `common/init.go`
  - 从环境变量初始化 SSO 相关配置

## 4. 用户头格式

当前实现兼容以下两种 JSON 结构。

### 4.1 推荐格式

```json
{
  "userInfo": {
    "userName": "sysadmin",
    "fullname": "陈敏",
    "userId": "sysadmin",
    "email": "chenmin25@gt.cn"
  }
}
```

### 4.2 也兼容直接对象格式

```json
{
  "userName": "sysadmin",
  "fullname": "陈敏",
  "userId": "sysadmin",
  "email": "chenmin25@gt.cn"
}
```

如果网关传的是 URL 编码后的 JSON，本实现也会自动解码。

## 5. 用户匹配规则

当前自动登录/注册的匹配优先级如下：

1. `oidc_id = gateway:<userId>`
2. `email`
3. `username`

其中：

- `userId` 会被映射成内部唯一绑定值：`gateway:<userId>`
- 默认前缀为 `gateway:`
- 这个值写入 `users.oidc_id`

例如：

- 网关传入 `userId = sysadmin`
- 系统内部绑定值就是 `gateway:sysadmin`

## 6. 自动注册行为

当找不到匹配用户时，系统会自动创建新用户：

- `username` 优先使用 `userName`
- 如果冲突，则自动追加后缀生成新用户名
- `display_name` 优先使用 `fullname`
- `email` 使用 `email`
- `role = 普通用户`
- `status = 启用`
- `oidc_id = gateway:<userId>`

### 6.1 自动注册用户密码

自动注册用户会生成一个随机密码并哈希保存。

注意：

- 这个密码不是固定值
- 也不会返回给前端
- 因此用户实际上不能通过“用户名 + 已知密码”方式登录

换句话说：

- 自动注册用户默认是给 SSO 使用的
- 不是给本地密码登录直接使用的

如果后续希望允许这些用户使用密码登录，建议额外增加：

- 用户首次设置密码
- 或管理员后台重置密码

## 7. 环境变量配置

本次新增以下环境变量。

### 7.1 必配开关

```env
USERINFO_AUTO_LOGIN_ENABLED=true
```

含义：

- 开启基于 `userinfo` 头的自动登录

### 7.2 可选配置

```env
USERINFO_AUTO_REGISTER_ENABLED=true
USERINFO_HEADER_NAME=userinfo
USERINFO_OIDC_PREFIX=gateway:
```

说明：

- `USERINFO_AUTO_REGISTER_ENABLED`
  - 是否允许首次自动注册
  - 默认 `true`

- `USERINFO_HEADER_NAME`
  - 从哪个请求头读取用户信息
  - 默认 `userinfo`

- `USERINFO_OIDC_PREFIX`
  - 外部用户标识映射到 `oidc_id` 时的前缀
  - 默认 `gateway:`

## 8. 使用方法

### 8.1 Kong 网关侧

确保请求转发到 `new-api` 时，携带 `userinfo` 请求头。

请求头内容应为 JSON 或 URL 编码后的 JSON。

### 8.2 `new-api` 服务侧

启动时带上以下环境变量：

```env
USERINFO_AUTO_LOGIN_ENABLED=true
USERINFO_AUTO_REGISTER_ENABLED=true
USERINFO_HEADER_NAME=userinfo
USERINFO_OIDC_PREFIX=gateway:
```

如果是本地测试 SQLite，也可以这样启动：

```env
PORT=3001
SQL_DSN=
LOG_SQL_DSN=
SQLITE_PATH=C:\temp\new-api\tmp\sso-test.db?_busy_timeout=30000
SESSION_SECRET=sso-test-session-secret
USERINFO_AUTO_LOGIN_ENABLED=true
USERINFO_AUTO_REGISTER_ENABLED=true
USERINFO_HEADER_NAME=userinfo
USERINFO_OIDC_PREFIX=gateway:
REDIS_CONN_STRING=
MEMORY_CACHE_ENABLED=false
```

### 8.3 请求处理方式

当浏览器或前端请求进入 `new-api`：

- 如果用户尚未登录
- 且 `userinfo` 非空

系统会自动：

- 注册用户或匹配已有用户
- 写入 session
- 当前请求继续通过原有鉴权逻辑

因此前端不需要额外先调用登录接口。

## 9. 本地测试方法

### 9.1 SQLite 测试

如果本地没有可用 MySQL，建议先用 SQLite 测功能链路。

访问：

```text
http://127.0.0.1:3001/api/user/self
```

示例请求：

```bash
curl -i -c tmp/sso-cookies.txt ^
  -H "userinfo: %7B%22userInfo%22%3A%7B%22userName%22%3A%22sysadmin%22%2C%22fullname%22%3A%22%E9%99%88%E6%95%8F%E6%B5%8B%E8%AF%95%22%2C%22userId%22%3A%22sysadmin%22%2C%22email%22%3A%22chenmin25%40gt.cn%22%7D%7D" ^
  http://127.0.0.1:3001/api/user/self
```

验证 session：

```bash
curl -i -b tmp/sso-cookies.txt http://127.0.0.1:3001/api/user/self
```

### 9.2 MySQL 8 测试

已验证以下 MySQL 8 环境可正常运行：

- 主机：`ai.chenmin.org`
- 端口：`13306`
- 数据库：`newapi`
- 版本：`8.0.27`

测试结果：

- 自动注册成功
- 自动登录成功
- session 复用成功

### 9.3 不支持的 MySQL 版本

项目要求：

- SQLite
- MySQL >= 5.7.8
- PostgreSQL >= 9.6

如果使用过低版本 MySQL，例如 `5.5.x`，会在建表阶段失败。

本地已确认：

- `127.0.0.1:3306` 上的 `MySQL 5.5.62`
- 无法运行当前版本 `new-api`

## 10. 为什么访问首页会跳转到 `/setup`

这不是 SSO 逻辑导致的，而是项目原有初始化检查导致的。

前端会读取：

- `/api/status`

如果返回：

- `setup === false`

则自动跳转到：

- `/setup`

这说明系统整体还未完成初始化。

需要注意：

- SSO 自动注册用户成功
- 不代表系统已经完成初始化

系统初始化仍依赖：

- `setups` 表中存在初始化记录
- 或按原项目流程完成 `/api/setup`

因此：

- 如果数据库是新库
- 即便 SSO 用户已自动注册
- 首页仍可能因为 `setup=false` 被重定向到 `/setup`

## 11. 已知限制

### 11.1 自动注册用户不能直接密码登录

原因：

- 密码是随机生成的
- 不返回给前端

### 11.2 新库仍需要系统初始化

即使 SSO 自动注册成功，系统仍可能未初始化完成。

### 11.3 当前使用 `oidc_id` 存储外部网关身份标识

这是为了减少入侵，复用现有用户模型字段。

如果未来项目正式引入“企业 SSO / 网关 SSO”独立绑定模型，可以再迁移到单独字段或绑定表。

## 12. 推荐部署建议

生产环境建议：

1. 在 Kong 网关侧保证 `userinfo` 可信，禁止客户端伪造
2. `new-api` 不直接暴露到公网，至少不要绕过网关直接访问
3. 开启：

```env
USERINFO_AUTO_LOGIN_ENABLED=true
USERINFO_AUTO_REGISTER_ENABLED=true
```

4. 如果希望系统首页不跳 `/setup`，应先完成系统初始化
5. 如果后续需要密码登录，补充“设置密码/重置密码”功能，而不是暴露自动注册随机密码

## 13. 后续升级建议

本次改造已经尽量低入侵：

- 核心逻辑集中在一个新 middleware
- 原有登录控制器只做了很小的 session 复用改动

后续升级 `new-api` 时，重点关注这些文件是否有冲突：

- `main.go`
- `controller/user.go`
- `common/constants.go`
- `common/init.go`
- `middleware/userinfo_auto_login.go`
- `service/user_session.go`

如果上游后续调整登录态写入逻辑，优先保留：

- `service.SetupUserSession()`
- `middleware.UserInfoAutoLogin()`

即可较容易完成合并。
