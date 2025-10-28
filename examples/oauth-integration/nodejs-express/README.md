# Node.js Express OAuth 示例

使用 Node.js Express 集成 New API 的 OIDC 登录功能。

## 快速开始

### 1. 安装依赖

```bash
npm install
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改配置：

```bash
cp .env.example .env
```

编辑 `.env` 文件：

```env
NEW_API_URL=https://your-new-api.com
OIDC_AUTH_ENDPOINT=https://your-keycloak.com/realms/master/protocol/openid-connect/auth
OIDC_CLIENT_ID=new-api-client
SESSION_SECRET=your-random-secret-key
```

### 3. 启动服务器

```bash
# 开发模式（使用 nodemon 自动重启）
npm run dev

# 生产模式
npm start
```

### 4. 访问应用

打开浏览器访问 http://localhost:3000

## 功能说明

### 路由列表

| 路径 | 方法 | 说明 |
|------|------|------|
| / | GET | 首页，显示登录按钮和状态 |
| /login | GET | 发起 OIDC 登录流程 |
| /callback | GET | OAuth 回调处理（可选） |
| /test | GET | 测试与 New API 的连接 |
| /user | GET | 获取当前登录用户信息 |
| /logout | GET | 退出登录 |
| /health | GET | 健康检查 |

### OAuth 流程

1. **用户访问首页** (`/`)
   - 显示登录按钮和当前配置

2. **点击登录** (`/login`)
   - 向 New API 请求 OAuth state
   - 将 state 保存到 session
   - 构建授权 URL
   - 重定向到 OIDC 提供商

3. **用户授权**
   - 在 OIDC 提供商页面登录
   - 同意授权

4. **回调处理**
   - OIDC 提供商重定向回 New API (`/oauth/oidc`)
   - New API 自动处理：
     - 验证 state
     - 交换 access_token
     - 获取用户信息
     - 创建或更新用户
     - 设置登录 session

5. **登录成功**
   - 用户可以开始使用服务

## 代码结构

```javascript
const express = require('express');
const session = require('express-session');
const axios = require('axios');

// 1. 配置
const config = {
  newApiUrl: process.env.NEW_API_URL,
  oidcAuthEndpoint: process.env.OIDC_AUTH_ENDPOINT,
  oidcClientId: process.env.OIDC_CLIENT_ID,
};

// 2. Session 中间件
app.use(session({
  secret: process.env.SESSION_SECRET,
  resave: false,
  saveUninitialized: true,
}));

// 3. 登录路由
app.get('/login', async (req, res) => {
  // 获取 state
  const stateResponse = await axios.get(`${config.newApiUrl}/api/oauth/state`);
  const state = stateResponse.data.data;
  
  // 保存 state
  req.session.oauthState = state;
  
  // 构建授权 URL
  const authUrl = new URL(config.oidcAuthEndpoint);
  authUrl.searchParams.set('client_id', config.oidcClientId);
  authUrl.searchParams.set('redirect_uri', `${config.newApiUrl}/oauth/oidc`);
  authUrl.searchParams.set('response_type', 'code');
  authUrl.searchParams.set('scope', 'openid profile email');
  authUrl.searchParams.set('state', state);
  
  // 重定向
  res.redirect(authUrl.toString());
});
```

## 自定义扩展

### 1. 自定义回调处理

如果你想自己处理 OAuth 回调而不是让 New API 处理：

```javascript
app.get('/callback', async (req, res) => {
  const { code, state } = req.query;
  
  // 验证 state
  if (state !== req.session.oauthState) {
    return res.status(403).send('Invalid state');
  }
  
  // 使用 code 交换 token（需要配置 OIDC client secret）
  // 获取用户信息
  // 创建本地会话
  
  res.redirect('/dashboard');
});
```

### 2. 添加中间件保护路由

```javascript
// 认证中间件
function requireAuth(req, res, next) {
  if (!req.session.user) {
    return res.redirect('/login');
  }
  next();
}

// 受保护的路由
app.get('/dashboard', requireAuth, (req, res) => {
  res.send(`Welcome, ${req.session.user.username}!`);
});
```

### 3. 代理 New API 请求

```javascript
app.use('/api', async (req, res) => {
  try {
    const response = await axios({
      method: req.method,
      url: `${config.newApiUrl}${req.path}`,
      data: req.body,
      headers: {
        'Cookie': req.headers.cookie // 转发 cookie
      }
    });
    res.json(response.data);
  } catch (error) {
    res.status(error.response?.status || 500).json({
      error: error.message
    });
  }
});
```

## 生产环境部署

### 使用 PM2

```bash
# 安装 PM2
npm install -g pm2

# 启动应用
pm2 start server.js --name new-api-oauth

# 设置开机自启
pm2 startup
pm2 save
```

### 使用 Docker

创建 `Dockerfile`:

```dockerfile
FROM node:18-alpine

WORKDIR /app

COPY package*.json ./
RUN npm ci --only=production

COPY . .

EXPOSE 3000

CMD ["node", "server.js"]
```

构建并运行：

```bash
docker build -t new-api-oauth-example .
docker run -p 3000:3000 --env-file .env new-api-oauth-example
```

### 环境变量配置

生产环境建议通过环境变量或密钥管理服务配置：

```bash
export NEW_API_URL=https://your-new-api.com
export OIDC_AUTH_ENDPOINT=https://your-oidc.com/auth
export OIDC_CLIENT_ID=your-client-id
export SESSION_SECRET=$(openssl rand -base64 32)
export NODE_ENV=production
```

### Nginx 反向代理

```nginx
server {
    listen 80;
    server_name example.com;

    location / {
        proxy_pass http://localhost:3000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## 安全建议

1. **使用 HTTPS**
   - 生产环境必须使用 HTTPS
   - 确保 session cookie 设置 `secure: true`

2. **保护敏感信息**
   - 不要在代码中硬编码密钥
   - 使用环境变量或密钥管理服务
   - 添加 `.env` 到 `.gitignore`

3. **Session 安全**
   - 使用强随机字符串作为 session secret
   - 设置合理的 session 过期时间
   - 使用 Redis 等外部存储（生产环境）

4. **CSRF 保护**
   - OAuth state 参数提供基本保护
   - 可以添加额外的 CSRF token

5. **速率限制**
   - 添加请求速率限制
   - 防止暴力攻击

示例使用 express-rate-limit:

```javascript
const rateLimit = require('express-rate-limit');

const loginLimiter = rateLimit({
  windowMs: 15 * 60 * 1000, // 15 分钟
  max: 5, // 最多 5 次请求
  message: '登录尝试次数过多，请稍后再试'
});

app.get('/login', loginLimiter, async (req, res) => {
  // ...
});
```

## 故障排查

### 问题 1: 无法连接到 New API

**检查：**
```bash
curl https://your-new-api.com/api/status
```

### 问题 2: State 验证失败

**可能原因：**
- Session 未正确保存
- Cookie 被阻止

**解决：**
- 检查浏览器是否启用 Cookie
- 检查 session 配置

### 问题 3: OIDC 授权失败

**检查：**
- Client ID 是否正确
- 重定向 URI 是否匹配
- 用户是否有权限

## 许可证

MIT
