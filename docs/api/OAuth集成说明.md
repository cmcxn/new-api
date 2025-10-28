# OAuth/OIDC 第三方登录集成说明

本次更新为 New API 添加了完整的 OAuth/OIDC 使用文档和示例代码，帮助开发者快速集成单点登录（SSO）功能。

## 📚 新增文档

### 1. OAuth/OIDC 使用指南
**位置**: `/docs/api/oauth_usage_guide.md`

这是一份详尽的 OAuth/OIDC 集成指南，包含：

- **概述**: 支持的第三方登录方式介绍
- **OIDC 配置**: 如何在身份提供商（Keycloak、Auth0、Azure AD 等）创建应用
- **集成步骤**: 从配置到实现的完整流程
- **示例代码**: 
  - React 前端集成
  - OAuth 回调处理
  - Node.js 后端示例
  - Python Flask 示例
  - 完整的 HTML 测试页面
- **常见问题**: 详细的故障排查指南
- **高级配置**: Docker Compose 测试环境等

### 2. 更新 Web API 文档
**位置**: `/docs/api/web_api.md`

在 OAuth 章节添加了文档和示例的引用链接，方便开发者快速找到详细说明。

## 🎯 示例项目

### 示例目录结构
```
examples/oauth-integration/
├── README.md                          # 示例项目总览
├── simple-html/                       # 简单 HTML/JS 示例
│   └── index.html                     # 开箱即用的测试页面
└── nodejs-express/                    # Node.js Express 应用
    ├── package.json                   # NPM 依赖配置
    ├── server.js                      # Express 服务器代码
    ├── .env.example                   # 环境变量示例
    └── README.md                      # 详细使用说明
```

### 1. 简单 HTML 示例
**位置**: `/examples/oauth-integration/simple-html/`

- **特点**: 无需任何依赖，直接在浏览器中运行
- **功能**: 
  - 可视化配置界面
  - 测试连接功能
  - 完整的 OAuth 登录流程演示
  - 详细的日志输出
- **使用方法**: 
  ```bash
  cd examples/oauth-integration/simple-html
  python3 -m http.server 8000
  # 访问 http://localhost:8000
  ```

### 2. Node.js Express 示例
**位置**: `/examples/oauth-integration/nodejs-express/`

- **特点**: 生产级别的后端应用示例
- **功能**:
  - Session 管理
  - 环境变量配置
  - 路由保护
  - 错误处理
  - 健康检查
- **使用方法**:
  ```bash
  cd examples/oauth-integration/nodejs-express
  npm install
  cp .env.example .env
  # 编辑 .env 配置
  npm start
  # 访问 http://localhost:3000
  ```

## 🔧 快速开始

### 前置条件
1. 已部署 New API 实例
2. 已配置 OIDC 提供商（Keycloak、Auth0 等）
3. 获取了 Client ID 和 Client Secret

### 步骤 1: 配置 OIDC 提供商
以 Keycloak 为例：
```
1. 登录 Keycloak 管理控制台
2. 创建 Client，Client ID 设为 "new-api-client"
3. 配置重定向 URI: https://your-new-api.com/oauth/oidc
4. 获取 Client Secret
```

### 步骤 2: 在 New API 中配置
以 Root 管理员登录 New API：
```
1. 进入"系统设置" → "OAuth 设置"
2. 填写 OIDC 配置：
   - Client ID
   - Client Secret
   - 授权端点
   - Token 端点
   - 用户信息端点
3. 启用 OIDC 登录
```

### 步骤 3: 测试登录
使用提供的示例项目测试：
```bash
# 使用 HTML 示例
cd examples/oauth-integration/simple-html
python3 -m http.server 8000

# 或使用 Node.js 示例
cd examples/oauth-integration/nodejs-express
npm install && npm start
```

## 🎨 功能亮点

### 1. 完整的 OAuth 2.0 流程
- ✅ 授权码模式 (Authorization Code Flow)
- ✅ State 参数防 CSRF 攻击
- ✅ 自动用户创建和登录
- ✅ Session 管理

### 2. 支持多种 OIDC 提供商
- Keycloak
- Auth0
- Okta
- Azure AD / Microsoft Entra ID
- Google OAuth
- 自建 OAuth 2.0 服务器

### 3. 详细的文档和示例
- 📖 中文详细指南
- 💻 开箱即用的示例代码
- 🔍 常见问题解答
- 🛠️ 生产环境部署建议

### 4. 开发者友好
- 清晰的代码注释
- 完整的错误处理
- 详细的日志输出
- 易于扩展和定制

## 📖 使用场景

### 1. 企业内部系统集成
将 New API 集成到企业现有的身份认证系统（如 Active Directory、LDAP）：
```
企业员工 → OIDC 提供商（AD/LDAP） → New API
```

### 2. 多租户 SaaS 应用
为不同客户提供独立的 OIDC 配置：
```
客户 A → Auth0 → New API
客户 B → Okta → New API
```

### 3. 第三方应用集成
允许用户使用现有账户登录：
```
用户 → Google/GitHub/微信 → New API
```

## 🔐 安全性

所有示例都包含了安全最佳实践：

1. **CSRF 保护**: 使用 State 参数
2. **Session 安全**: 加密的 session cookie
3. **HTTPS**: 生产环境强制使用
4. **密钥保护**: 环境变量存储敏感信息
5. **限流**: 防止暴力攻击

## 📝 OAuth 工作流程

```mermaid
sequenceDiagram
    participant 用户
    participant 应用
    participant NewAPI
    participant OIDC

    用户->>应用: 1. 点击登录
    应用->>NewAPI: 2. GET /api/oauth/state
    NewAPI->>应用: 3. 返回 state
    应用->>OIDC: 4. 重定向到授权页面
    用户->>OIDC: 5. 登录并授权
    OIDC->>NewAPI: 6. 回调 /oauth/oidc?code=xxx
    NewAPI->>OIDC: 7. 交换 access_token
    NewAPI->>OIDC: 8. 获取用户信息
    NewAPI->>NewAPI: 9. 创建/更新用户
    NewAPI->>用户: 10. 登录成功
```

## 🌟 主要 API 端点

| 端点 | 方法 | 说明 |
|------|------|------|
| `/api/oauth/state` | GET | 获取 OAuth state（防 CSRF） |
| `/api/oauth/oidc` | GET | OIDC 回调端点 |
| `/api/oauth/github` | GET | GitHub OAuth |
| `/api/oauth/wechat` | GET | 微信登录 |
| `/api/user/self` | GET | 获取当前用户信息 |

## 🚀 下一步

1. **阅读文档**: 查看 `/docs/api/oauth_usage_guide.md`
2. **尝试示例**: 运行 HTML 或 Node.js 示例
3. **配置系统**: 在 New API 中启用 OIDC
4. **开始集成**: 根据示例集成到你的应用

## 💡 提示

- 开发环境可以使用 Docker Compose 快速搭建测试环境
- 生产环境请务必使用 HTTPS 和强密码
- 遇到问题请查看文档中的"常见问题"章节
- 可以参考 Node.js 示例扩展更多功能

## 📞 获取帮助

如有问题，请：
1. 查看 `/docs/api/oauth_usage_guide.md` 的常见问题章节
2. 检查示例代码中的注释
3. 在 GitHub Issues 提问

---

**作者**: GitHub Copilot  
**日期**: 2025-10-28  
**版本**: 1.0.0
