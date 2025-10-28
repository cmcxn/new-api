# OAuth / 第三方登录使用指南

本文档详细介绍如何使用 New API 的 OAuth/OIDC 功能与您的系统进行单点登录（SSO）集成。

## 目录
1. [概述](#概述)
2. [OIDC 通用 OAuth 配置](#oidc-通用-oauth-配置)
3. [集成步骤](#集成步骤)
4. [示例代码](#示例代码)
5. [常见问题](#常见问题)

---

## 概述

New API 支持多种第三方登录方式：
- **GitHub OAuth** - GitHub 账户登录
- **OIDC (OpenID Connect)** - 通用 OAuth 2.0 / OIDC 提供商
- **LinuxDo** - LinuxDo 社区登录
- **微信** - 微信扫码登录
- **Telegram** - Telegram 账户登录

本指南主要聚焦于 **OIDC 通用 OAuth** 的使用，因为它是最灵活的方式，可以与任何支持 OpenID Connect 标准的身份提供商集成。

### 支持的 OIDC 提供商
- Keycloak
- Okta
- Auth0
- Azure AD / Microsoft Entra ID
- Google OAuth
- 自建 OAuth 2.0 服务器

---

## OIDC 通用 OAuth 配置

### 1. 在身份提供商创建应用

以 Keycloak 为例：

1. 登录到 Keycloak 管理控制台
2. 选择或创建一个 Realm
3. 进入 **Clients** → **Create client**
4. 配置客户端：
   ```
   Client type: OpenID Connect
   Client ID: new-api-client
   ```
5. 在 **Settings** 标签页配置：
   ```
   Access Type: confidential
   Valid Redirect URIs: https://your-domain.com/oauth/oidc
   Web Origins: https://your-domain.com
   ```
6. 在 **Credentials** 标签页获取 **Client Secret**

### 2. 获取 OIDC 配置端点

大多数 OIDC 提供商都提供 Well-Known 配置端点：

```
Keycloak: https://your-keycloak.com/realms/{realm}/.well-known/openid-configuration
Auth0: https://{tenant}.auth0.com/.well-known/openid-configuration
Google: https://accounts.google.com/.well-known/openid-configuration
Azure AD: https://login.microsoftonline.com/{tenant}/v2.0/.well-known/openid-configuration
```

访问此端点可获取：
- `authorization_endpoint` - 授权端点
- `token_endpoint` - Token 端点
- `userinfo_endpoint` - 用户信息端点

### 3. 在 New API 中配置 OIDC

以管理员（Root）身份登录 New API，进入 **系统设置** → **OAuth 设置**：

```json
{
  "enabled": true,
  "client_id": "new-api-client",
  "client_secret": "your-client-secret-here",
  "well_known": "https://your-keycloak.com/realms/master/.well-known/openid-configuration",
  "authorization_endpoint": "https://your-keycloak.com/realms/master/protocol/openid-connect/auth",
  "token_endpoint": "https://your-keycloak.com/realms/master/protocol/openid-connect/token",
  "user_info_endpoint": "https://your-keycloak.com/realms/master/protocol/openid-connect/userinfo"
}
```

**字段说明：**
- `enabled` - 是否启用 OIDC 登录
- `client_id` - 在身份提供商创建的客户端 ID
- `client_secret` - 客户端密钥
- `well_known` - Well-Known 配置端点 URL（可选，用于自动发现）
- `authorization_endpoint` - 授权端点 URL
- `token_endpoint` - Token 端点 URL
- `user_info_endpoint` - 用户信息端点 URL

---

## 集成步骤

### 步骤 1：配置重定向 URI

确保在身份提供商中配置的重定向 URI 与 New API 部署地址一致：

```
https://your-new-api-domain.com/oauth/oidc
```

### 步骤 2：前端发起登录

用户点击 "OIDC 登录" 按钮时，前端执行以下流程：

1. **获取 OAuth State**（防 CSRF）
   ```javascript
   GET /api/oauth/state
   ```
   
   响应示例：
   ```json
   {
     "success": true,
     "message": "",
     "data": "randomStateString123"
   }
   ```

2. **重定向到授权端点**
   ```javascript
   const authUrl = `${authorization_endpoint}?client_id=${client_id}&redirect_uri=${redirect_uri}&response_type=code&scope=openid%20profile%20email&state=${state}`;
   window.location.href = authUrl;
   ```

### 步骤 3：授权回调处理

用户在身份提供商完成登录后，会被重定向回：
```
https://your-new-api-domain.com/oauth/oidc?code=AUTH_CODE&state=STATE
```

New API 后端会：
1. 验证 `state` 参数防止 CSRF 攻击
2. 使用 `code` 交换 access_token
3. 使用 access_token 获取用户信息
4. 创建或更新用户账户
5. 设置登录会话

### 步骤 4：登录成功

登录成功后，前端会收到用户信息和 session token，可以开始使用 API。

---

## 示例代码

### 示例 1：前端 React 集成

```jsx
import React, { useState } from 'react';
import axios from 'axios';

const OIDCLogin = () => {
  const [loading, setLoading] = useState(false);

  const handleOIDCLogin = async () => {
    setLoading(true);
    try {
      // 1. 获取 state
      const stateRes = await axios.get('/api/oauth/state');
      const state = stateRes.data.data;

      // 2. 获取系统 OIDC 配置（从系统状态接口）
      const statusRes = await axios.get('/api/status');
      const { oidc_enabled, oidc_client_id, oidc_authorization_endpoint } = statusRes.data;

      if (!oidc_enabled) {
        alert('OIDC 登录未启用');
        return;
      }

      // 3. 构建授权 URL
      const redirectUri = `${window.location.origin}/oauth/oidc`;
      const authUrl = new URL(oidc_authorization_endpoint);
      authUrl.searchParams.set('client_id', oidc_client_id);
      authUrl.searchParams.set('redirect_uri', redirectUri);
      authUrl.searchParams.set('response_type', 'code');
      authUrl.searchParams.set('scope', 'openid profile email');
      authUrl.searchParams.set('state', state);

      // 4. 重定向到授权页面
      window.location.href = authUrl.toString();
    } catch (error) {
      console.error('OIDC login error:', error);
      alert('登录失败');
      setLoading(false);
    }
  };

  return (
    <button onClick={handleOIDCLogin} disabled={loading}>
      {loading ? '跳转中...' : '使用 OIDC 登录'}
    </button>
  );
};

export default OIDCLogin;
```

### 示例 2：OAuth 回调页面处理

```jsx
import React, { useEffect } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';

const OAuthCallback = () => {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();

  useEffect(() => {
    const handleCallback = async () => {
      const code = searchParams.get('code');
      const state = searchParams.get('state');
      const error = searchParams.get('error');

      if (error) {
        console.error('OAuth error:', error);
        navigate('/login?error=' + error);
        return;
      }

      if (!code || !state) {
        navigate('/login?error=invalid_callback');
        return;
      }

      // New API 后端会自动处理 code 交换和用户创建/登录
      // 前端只需等待重定向或检查登录状态
      try {
        // 检查登录状态
        const response = await fetch('/api/user/self');
        if (response.ok) {
          navigate('/dashboard');
        } else {
          navigate('/login?error=auth_failed');
        }
      } catch (error) {
        console.error('Check login status error:', error);
        navigate('/login?error=auth_failed');
      }
    };

    handleCallback();
  }, [searchParams, navigate]);

  return <div>正在处理登录...</div>;
};

export default OAuthCallback;
```

### 示例 3：Node.js 后端测试 OIDC 流程

```javascript
const express = require('express');
const axios = require('axios');
const session = require('express-session');

const app = express();

// 配置
const config = {
  newApiUrl: 'https://your-new-api.com',
  oidcAuthEndpoint: 'https://your-keycloak.com/realms/master/protocol/openid-connect/auth',
  oidcClientId: 'new-api-client',
  redirectUri: 'http://localhost:3000/callback'
};

app.use(session({
  secret: 'your-session-secret',
  resave: false,
  saveUninitialized: true
}));

// 发起登录
app.get('/login', async (req, res) => {
  try {
    // 从 New API 获取 state
    const stateRes = await axios.get(`${config.newApiUrl}/api/oauth/state`);
    const state = stateRes.data.data;
    
    // 保存 state 到 session
    req.session.oauthState = state;
    
    // 构建授权 URL
    const authUrl = new URL(config.oidcAuthEndpoint);
    authUrl.searchParams.set('client_id', config.oidcClientId);
    authUrl.searchParams.set('redirect_uri', config.redirectUri);
    authUrl.searchParams.set('response_type', 'code');
    authUrl.searchParams.set('scope', 'openid profile email');
    authUrl.searchParams.set('state', state);
    
    res.redirect(authUrl.toString());
  } catch (error) {
    res.status(500).send('Error initiating login');
  }
});

// 处理回调
app.get('/callback', async (req, res) => {
  const { code, state } = req.query;
  
  // 验证 state
  if (state !== req.session.oauthState) {
    return res.status(403).send('Invalid state parameter');
  }
  
  // 将用户重定向到 New API 的 OAuth 回调端点
  res.redirect(`${config.newApiUrl}/oauth/oidc?code=${code}&state=${state}`);
});

app.listen(3000, () => {
  console.log('Test server running on http://localhost:3000');
});
```

### 示例 4：Python Flask 应用集成

```python
from flask import Flask, redirect, request, session, url_for
import requests
import secrets

app = Flask(__name__)
app.secret_key = 'your-secret-key'

# 配置
NEW_API_URL = 'https://your-new-api.com'
OIDC_AUTH_ENDPOINT = 'https://your-keycloak.com/realms/master/protocol/openid-connect/auth'
OIDC_CLIENT_ID = 'new-api-client'

@app.route('/login')
def login():
    # 从 New API 获取 state
    response = requests.get(f'{NEW_API_URL}/api/oauth/state')
    state = response.json()['data']
    
    # 保存 state
    session['oauth_state'] = state
    
    # 构建授权 URL
    params = {
        'client_id': OIDC_CLIENT_ID,
        'redirect_uri': url_for('callback', _external=True),
        'response_type': 'code',
        'scope': 'openid profile email',
        'state': state
    }
    
    auth_url = f"{OIDC_AUTH_ENDPOINT}?{'&'.join(f'{k}={v}' for k, v in params.items())}"
    return redirect(auth_url)

@app.route('/callback')
def callback():
    code = request.args.get('code')
    state = request.args.get('state')
    
    # 验证 state
    if state != session.get('oauth_state'):
        return 'Invalid state', 403
    
    # 重定向到 New API OAuth 回调
    return redirect(f'{NEW_API_URL}/oauth/oidc?code={code}&state={state}')

if __name__ == '__main__':
    app.run(debug=True, port=5000)
```

### 示例 5：完整的 OIDC 测试项目

创建一个简单的 HTML 页面测试 OIDC 登录：

```html
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>OIDC Login Test</title>
    <style>
        body {
            font-family: Arial, sans-serif;
            max-width: 800px;
            margin: 50px auto;
            padding: 20px;
        }
        .config {
            background: #f5f5f5;
            padding: 20px;
            border-radius: 5px;
            margin-bottom: 20px;
        }
        input {
            width: 100%;
            padding: 8px;
            margin: 5px 0;
            box-sizing: border-box;
        }
        button {
            background: #007bff;
            color: white;
            padding: 10px 20px;
            border: none;
            border-radius: 5px;
            cursor: pointer;
            font-size: 16px;
        }
        button:hover {
            background: #0056b3;
        }
        .result {
            background: #e9ecef;
            padding: 15px;
            border-radius: 5px;
            margin-top: 20px;
            white-space: pre-wrap;
        }
    </style>
</head>
<body>
    <h1>New API OIDC 登录测试</h1>
    
    <div class="config">
        <h2>配置</h2>
        <label>New API 地址:</label>
        <input type="text" id="newApiUrl" value="https://your-new-api.com" />
        
        <label>OIDC 授权端点:</label>
        <input type="text" id="authEndpoint" value="https://your-keycloak.com/realms/master/protocol/openid-connect/auth" />
        
        <label>Client ID:</label>
        <input type="text" id="clientId" value="new-api-client" />
    </div>
    
    <button onclick="startOIDCLogin()">开始 OIDC 登录</button>
    
    <div id="result" class="result" style="display: none;"></div>
    
    <script>
        async function startOIDCLogin() {
            const newApiUrl = document.getElementById('newApiUrl').value;
            const authEndpoint = document.getElementById('authEndpoint').value;
            const clientId = document.getElementById('clientId').value;
            const resultDiv = document.getElementById('result');
            
            try {
                // 1. 获取 state
                resultDiv.style.display = 'block';
                resultDiv.textContent = '正在获取 OAuth state...';
                
                const stateRes = await fetch(`${newApiUrl}/api/oauth/state`);
                const stateData = await stateRes.json();
                const state = stateData.data;
                
                resultDiv.textContent = `获取到 state: ${state}\n\n准备跳转到授权页面...`;
                
                // 2. 构建授权 URL
                const redirectUri = `${window.location.origin}/oauth/oidc`;
                const authUrl = new URL(authEndpoint);
                authUrl.searchParams.set('client_id', clientId);
                authUrl.searchParams.set('redirect_uri', `${newApiUrl}/oauth/oidc`);
                authUrl.searchParams.set('response_type', 'code');
                authUrl.searchParams.set('scope', 'openid profile email');
                authUrl.searchParams.set('state', state);
                
                resultDiv.textContent += `\n\n授权 URL: ${authUrl.toString()}`;
                
                // 3. 重定向
                setTimeout(() => {
                    window.location.href = authUrl.toString();
                }, 2000);
                
            } catch (error) {
                resultDiv.textContent = `错误: ${error.message}`;
            }
        }
        
        // 处理回调
        const urlParams = new URLSearchParams(window.location.search);
        if (urlParams.has('code')) {
            const code = urlParams.get('code');
            const state = urlParams.get('state');
            document.getElementById('result').style.display = 'block';
            document.getElementById('result').textContent = 
                `OAuth 回调接收到:\nCode: ${code}\nState: ${state}\n\n` +
                `New API 后端会自动处理此回调，创建或登录用户账户。`;
        }
    </script>
</body>
</html>
```

---

## 常见问题

### 1. OIDC 登录后显示 "state is empty or not same"

**原因：** Session 管理问题或 CSRF 保护验证失败。

**解决方案：**
- 确保浏览器启用了 Cookie
- 检查 New API 的 session 配置
- 确保在同一个浏览器会话中完成整个 OAuth 流程

### 2. 提示 "管理员未开启通过 OIDC 登录以及注册"

**原因：** OIDC 配置未启用。

**解决方案：**
- 以 Root 管理员身份登录
- 进入系统设置 → OAuth 设置
- 确保 `enabled` 字段设置为 `true`

### 3. 提示 "无法连接至 OIDC 服务器"

**原因：** New API 无法访问 OIDC 端点。

**解决方案：**
- 检查网络连接
- 确认 OIDC 端点 URL 正确
- 检查防火墙设置
- 验证 SSL/TLS 证书（如果使用 HTTPS）

### 4. 提示 "OIDC 获取 Token 失败"

**原因：** Client ID 或 Client Secret 配置错误。

**解决方案：**
- 验证 `client_id` 和 `client_secret` 是否正确
- 检查重定向 URI 是否在身份提供商中正确配置
- 查看 New API 日志获取详细错误信息

### 5. 用户信息为空

**原因：** OIDC 提供商返回的用户信息不包含必需字段。

**解决方案：**
- 确保 OIDC scope 包含 `openid`, `profile`, `email`
- 检查身份提供商的用户信息端点配置
- 验证用户在身份提供商中有 email 和 sub (subject) 字段

### 6. 如何绑定现有账户到 OIDC？

**步骤：**
1. 登录到 New API 账户
2. 进入个人设置 → 账户管理
3. 点击 "绑定 OIDC 账户"
4. 完成 OIDC 授权流程
5. 绑定成功后，可以使用 OIDC 登录

### 7. 如何配置多个 OIDC 提供商？

**当前限制：** New API 目前只支持配置一个 OIDC 提供商。

**解决方案：**
- 使用支持多个身份源的 OIDC 提供商（如 Keycloak）
- 在 Keycloak 中配置 Identity Providers 聚合多个身份源
- 用户可以在 Keycloak 登录页选择不同的登录方式

### 8. 如何调试 OIDC 登录问题？

**调试步骤：**
1. 检查浏览器开发者工具的网络请求
2. 查看 New API 后端日志
3. 验证 OIDC 配置端点是否可访问：
   ```bash
   curl https://your-oidc-provider/.well-known/openid-configuration
   ```
4. 使用 JWT 解码工具检查 access_token 和 id_token
5. 检查 OIDC 提供商的日志

---

## 高级配置

### 使用 Docker Compose 搭建测试环境

创建 `docker-compose.yml`：

```yaml
version: '3'

services:
  # Keycloak 作为 OIDC 提供商
  keycloak:
    image: quay.io/keycloak/keycloak:latest
    environment:
      KEYCLOAK_ADMIN: admin
      KEYCLOAK_ADMIN_PASSWORD: admin
    ports:
      - "8080:8080"
    command: start-dev

  # New API
  new-api:
    image: calciumion/new-api:latest
    ports:
      - "3000:3000"
    environment:
      - SQL_DSN=new-api:123456@tcp(mysql:3306)/new-api
      - SERVER_ADDRESS=http://localhost:3000
    depends_on:
      - mysql
      - keycloak

  # MySQL 数据库
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: 123456
      MYSQL_DATABASE: new-api
      MYSQL_USER: new-api
      MYSQL_PASSWORD: 123456
    volumes:
      - mysql-data:/var/lib/mysql

volumes:
  mysql-data:
```

启动测试环境：
```bash
docker-compose up -d
```

访问：
- Keycloak: http://localhost:8080 (admin/admin)
- New API: http://localhost:3000

### 配置 Keycloak 步骤

1. 登录 Keycloak 管理控制台
2. 创建新的 Client:
   - Client ID: `new-api-client`
   - Client Protocol: `openid-connect`
   - Access Type: `confidential`
   - Valid Redirect URIs: `http://localhost:3000/oauth/oidc`
3. 在 Credentials 标签获取 Client Secret
4. 在 New API 中配置：
   ```json
   {
     "enabled": true,
     "client_id": "new-api-client",
     "client_secret": "your-client-secret",
     "authorization_endpoint": "http://localhost:8080/realms/master/protocol/openid-connect/auth",
     "token_endpoint": "http://localhost:8080/realms/master/protocol/openid-connect/token",
     "user_info_endpoint": "http://localhost:8080/realms/master/protocol/openid-connect/userinfo"
   }
   ```

---

## API 接口说明

### GET /api/oauth/state

获取 OAuth state（用于 CSRF 防护）

**请求：**
```http
GET /api/oauth/state HTTP/1.1
```

**响应：**
```json
{
  "success": true,
  "message": "",
  "data": "randomStateString123"
}
```

### GET /api/oauth/oidc

OIDC OAuth 回调端点

**请求参数：**
- `code` - 授权码
- `state` - OAuth state（必须与之前获取的 state 一致）

**请求示例：**
```http
GET /api/oauth/oidc?code=AUTH_CODE&state=STATE HTTP/1.1
```

**成功响应：**
- 自动创建或登录用户
- 设置 session cookie
- 重定向到前端页面

**错误响应：**
```json
{
  "success": false,
  "message": "错误信息"
}
```

---

## 总结

本指南涵盖了 New API OAuth/OIDC 集成的完整流程：

1. ✅ 在身份提供商配置 OAuth 应用
2. ✅ 在 New API 中配置 OIDC 设置
3. ✅ 前端发起登录并处理回调
4. ✅ 用户自动创建和登录

通过以上步骤，您可以轻松地将 New API 与您的身份认证系统集成，实现单点登录（SSO）功能。

如有问题，请参考[常见问题](#常见问题)部分或查看 New API 的 GitHub Issues。
