# New API OAuth 集成示例项目

本目录包含多个示例项目，展示如何将 New API 的 OAuth/OIDC 功能集成到不同的应用中。

## 目录结构

```
oauth-integration/
├── README.md                          # 本文件
├── simple-html/                       # 简单的 HTML/JS 示例
│   ├── index.html                     # 登录页面
│   └── callback.html                  # OAuth 回调页面
├── nodejs-express/                    # Node.js Express 应用示例
│   ├── package.json
│   ├── server.js
│   └── README.md
├── python-flask/                      # Python Flask 应用示例
│   ├── requirements.txt
│   ├── app.py
│   └── README.md
├── react-spa/                         # React 单页应用示例
│   ├── package.json
│   ├── src/
│   └── README.md
└── docker-compose-example/            # Docker Compose 完整环境
    ├── docker-compose.yml
    └── README.md
```

## 快速开始

### 1. 简单 HTML 示例

最简单的集成方式，适合快速测试和学习。

```bash
cd simple-html
# 直接在浏览器中打开 index.html，或使用简单的 HTTP 服务器
python3 -m http.server 8000
# 访问 http://localhost:8000
```

### 2. Node.js Express 示例

完整的后端应用示例。

```bash
cd nodejs-express
npm install
npm start
# 访问 http://localhost:3000
```

### 3. Python Flask 示例

Python Web 应用示例。

```bash
cd python-flask
pip install -r requirements.txt
python app.py
# 访问 http://localhost:5000
```

### 4. React SPA 示例

现代前端单页应用示例。

```bash
cd react-spa
npm install
npm start
# 访问 http://localhost:3001
```

### 5. Docker Compose 完整环境

一键启动包含 Keycloak、New API 和示例应用的完整测试环境。

```bash
cd docker-compose-example
docker-compose up -d
# 访问 http://localhost:3000 (New API)
# 访问 http://localhost:8080 (Keycloak)
```

## 配置说明

所有示例都需要先配置以下信息：

### New API 配置

1. 部署 New API 实例
2. 以 Root 管理员登录
3. 进入系统设置 → OAuth 设置
4. 配置 OIDC 提供商信息

### OIDC 提供商配置

选择一个 OIDC 提供商（Keycloak、Auth0、Okta 等）：

1. 创建 OAuth 应用
2. 配置重定向 URI: `https://your-new-api.com/oauth/oidc`
3. 获取 Client ID 和 Client Secret
4. 获取授权端点、Token 端点和用户信息端点

### 示例应用配置

在每个示例的配置文件中填入：

```javascript
const config = {
  newApiUrl: 'https://your-new-api.com',      // New API 地址
  oidcClientId: 'your-client-id',             // Client ID
  oidcAuthEndpoint: 'https://...',            // 授权端点
};
```

## OAuth 流程说明

所有示例都实现了标准的 OAuth 2.0 授权码流程：

```mermaid
sequenceDiagram
    participant User as 用户浏览器
    participant App as 示例应用
    participant NewAPI as New API
    participant OIDC as OIDC 提供商

    User->>App: 1. 访问应用
    User->>App: 2. 点击登录按钮
    App->>NewAPI: 3. GET /api/oauth/state
    NewAPI->>App: 4. 返回 state
    App->>OIDC: 5. 重定向到授权页面
    User->>OIDC: 6. 输入凭证并授权
    OIDC->>NewAPI: 7. 回调 /oauth/oidc?code=xxx&state=xxx
    NewAPI->>OIDC: 8. 交换 code 获取 token
    OIDC->>NewAPI: 9. 返回 access_token
    NewAPI->>OIDC: 10. 获取用户信息
    OIDC->>NewAPI: 11. 返回用户信息
    NewAPI->>NewAPI: 12. 创建/更新用户
    NewAPI->>User: 13. 设置 session 并重定向
    User->>App: 14. 登录成功
```

## 测试流程

### 前置条件

1. 已部署 New API
2. 已配置 OIDC 提供商
3. 已在 New API 中配置 OIDC 设置

### 测试步骤

1. **启动示例应用**
   ```bash
   cd simple-html
   python3 -m http.server 8000
   ```

2. **访问登录页面**
   - 打开浏览器访问 http://localhost:8000

3. **配置参数**
   - 填入 New API 地址
   - 填入 OIDC 授权端点
   - 填入 Client ID

4. **开始登录**
   - 点击 "开始 OIDC 登录" 按钮
   - 浏览器会重定向到 OIDC 提供商登录页面

5. **完成授权**
   - 在 OIDC 提供商页面输入用户名和密码
   - 同意授权

6. **验证登录**
   - 自动重定向回 New API
   - New API 完成用户创建/登录
   - 可以通过 `/api/user/self` 验证登录状态

## 常见问题

### 1. 重定向 URI 不匹配

**错误信息：** `redirect_uri_mismatch`

**解决方案：**
- 确保在 OIDC 提供商中配置的重定向 URI 与实际使用的一致
- 注意协议（http/https）、域名、端口都必须完全匹配
- New API 的重定向 URI 固定为: `https://your-domain/oauth/oidc`

### 2. CORS 错误

**错误信息：** `Access to fetch at ... from origin ... has been blocked by CORS policy`

**解决方案：**
- New API 已正确配置 CORS
- 确保前端应用域名在允许列表中
- 如果使用开发环境，可以使用代理或禁用浏览器 CORS 检查

### 3. State 验证失败

**错误信息：** `state is empty or not same`

**解决方案：**
- 确保在整个 OAuth 流程中使用同一个浏览器会话
- 检查浏览器是否启用 Cookie
- 不要在流程中间刷新页面

### 4. 用户信息不完整

**问题：** 登录成功但缺少用户信息

**解决方案：**
- 检查 OIDC scope 是否包含 `openid profile email`
- 确认身份提供商返回的用户信息包含 `sub` 和 `email` 字段
- 查看 New API 日志获取详细信息

## 进阶配置

### 自定义回调处理

如果需要在 OAuth 回调后执行自定义逻辑，可以：

1. 监听 New API 的重定向
2. 检查用户登录状态
3. 执行自定义操作（如跳转到特定页面）

示例：

```javascript
// 在 OAuth 回调页面
async function handleOAuthCallback() {
  const params = new URLSearchParams(window.location.search);
  const code = params.get('code');
  const state = params.get('state');
  
  if (code && state) {
    // 等待 New API 处理完成
    await new Promise(resolve => setTimeout(resolve, 2000));
    
    // 检查登录状态
    const response = await fetch('/api/user/self');
    if (response.ok) {
      const user = await response.json();
      console.log('登录成功:', user);
      
      // 自定义逻辑
      if (user.role === 'admin') {
        window.location.href = '/admin';
      } else {
        window.location.href = '/dashboard';
      }
    }
  }
}
```

### 账户绑定功能

如果用户已经有账户，可以绑定 OIDC：

```javascript
async function bindOIDCAccount() {
  // 1. 确保用户已登录
  const userResponse = await fetch('/api/user/self');
  if (!userResponse.ok) {
    alert('请先登录');
    return;
  }
  
  // 2. 获取 state
  const stateRes = await fetch('/api/oauth/state');
  const state = await stateRes.json().data;
  
  // 3. 发起绑定流程（与登录流程相同）
  const authUrl = buildOIDCAuthUrl(state);
  window.location.href = authUrl;
  
  // New API 会检测到用户已登录，自动执行绑定而非登录
}
```

### 登出处理

实现完整的登出流程：

```javascript
async function logout() {
  // 1. 调用 New API 登出接口
  await fetch('/api/user/logout');
  
  // 2. 可选：同时登出 OIDC 提供商
  const oidcLogoutUrl = 'https://your-oidc-provider/logout';
  window.location.href = oidcLogoutUrl;
}
```

## 生产环境部署建议

### 安全性

1. **使用 HTTPS**
   - 所有 OAuth 流程必须使用 HTTPS
   - 配置有效的 SSL 证书

2. **保护敏感信息**
   - Client Secret 不要暴露给前端
   - 使用环境变量存储配置

3. **CSRF 保护**
   - 始终验证 state 参数
   - 使用加密的 session

4. **限流**
   - New API 已内置限流
   - 可以额外在应用层面添加限流

### 性能优化

1. **缓存配置**
   - 缓存 OIDC 提供商的配置信息
   - 减少不必要的网络请求

2. **异步处理**
   - 使用异步方式处理 OAuth 回调
   - 避免阻塞用户界面

3. **错误处理**
   - 实现完善的错误处理机制
   - 提供友好的错误提示

### 监控和日志

1. **日志记录**
   - 记录所有 OAuth 流程
   - 便于问题排查

2. **监控指标**
   - 监控登录成功率
   - 跟踪错误率和响应时间

## 参考资料

- [New API OAuth 使用指南](../docs/api/oauth_usage_guide.md)
- [OAuth 2.0 RFC 6749](https://tools.ietf.org/html/rfc6749)
- [OpenID Connect Core 1.0](https://openid.net/specs/openid-connect-core-1_0.html)
- [Keycloak 文档](https://www.keycloak.org/documentation)

## 许可证

本示例项目遵循 New API 的开源许可证。

## 贡献

欢迎提交 Issue 和 Pull Request 改进这些示例！
