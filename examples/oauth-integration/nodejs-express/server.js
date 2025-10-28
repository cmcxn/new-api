const express = require('express');
const session = require('express-session');
const axios = require('axios');
require('dotenv').config();

const app = express();
const PORT = process.env.PORT || 3000;

// 配置（可以从 .env 文件读取）
const config = {
  newApiUrl: process.env.NEW_API_URL || 'https://your-new-api.com',
  oidcAuthEndpoint: process.env.OIDC_AUTH_ENDPOINT || 'https://your-keycloak.com/realms/master/protocol/openid-connect/auth',
  oidcClientId: process.env.OIDC_CLIENT_ID || 'new-api-client',
  sessionSecret: process.env.SESSION_SECRET || 'your-session-secret-change-me'
};

// 中间件
app.use(express.json());
app.use(express.urlencoded({ extended: true }));
app.use(session({
  secret: config.sessionSecret,
  resave: false,
  saveUninitialized: true,
  cookie: { 
    secure: process.env.NODE_ENV === 'production', // 生产环境使用 HTTPS
    maxAge: 24 * 60 * 60 * 1000 // 24 小时
  }
}));

// 设置视图引擎
app.set('view engine', 'ejs');

// 首页
app.get('/', (req, res) => {
  res.send(`
    <!DOCTYPE html>
    <html>
    <head>
      <title>New API OAuth Example - Node.js Express</title>
      <style>
        body {
          font-family: Arial, sans-serif;
          max-width: 800px;
          margin: 50px auto;
          padding: 20px;
          background: #f5f5f5;
        }
        .container {
          background: white;
          padding: 30px;
          border-radius: 8px;
          box-shadow: 0 2px 10px rgba(0,0,0,0.1);
        }
        h1 { color: #333; }
        .button {
          display: inline-block;
          padding: 12px 24px;
          background: #007bff;
          color: white;
          text-decoration: none;
          border-radius: 5px;
          margin: 10px 5px;
        }
        .button:hover {
          background: #0056b3;
        }
        .info {
          background: #e9ecef;
          padding: 15px;
          border-radius: 5px;
          margin-top: 20px;
        }
        .config {
          background: #f8f9fa;
          padding: 15px;
          border-radius: 5px;
          margin: 20px 0;
          font-family: monospace;
          font-size: 12px;
        }
      </style>
    </head>
    <body>
      <div class="container">
        <h1>🔐 New API OAuth Example</h1>
        <p>使用 Node.js Express 集成 New API 的 OIDC 登录</p>
        
        <div class="config">
          <strong>当前配置:</strong><br>
          New API URL: ${config.newApiUrl}<br>
          OIDC Auth Endpoint: ${config.oidcAuthEndpoint}<br>
          Client ID: ${config.oidcClientId}
        </div>
        
        <a href="/login" class="button">开始 OIDC 登录</a>
        <a href="/test" class="button" style="background: #6c757d;">测试连接</a>
        
        ${req.session.user ? `
          <div class="info">
            <strong>✓ 已登录</strong><br>
            用户名: ${req.session.user.username}<br>
            邮箱: ${req.session.user.email}<br>
            <a href="/logout">退出登录</a>
          </div>
        ` : ''}
        
        <div class="info">
          <strong>工作流程:</strong>
          <ol>
            <li>点击 "开始 OIDC 登录" 按钮</li>
            <li>系统从 New API 获取 OAuth state</li>
            <li>重定向到 OIDC 提供商授权页面</li>
            <li>用户完成登录和授权</li>
            <li>OIDC 提供商回调到 New API</li>
            <li>New API 完成用户创建/登录</li>
            <li>用户可以开始使用服务</li>
          </ol>
        </div>
      </div>
    </body>
    </html>
  `);
});

// 测试连接
app.get('/test', async (req, res) => {
  try {
    const response = await axios.get(`${config.newApiUrl}/api/status`);
    res.json({
      success: true,
      message: '连接成功',
      data: response.data
    });
  } catch (error) {
    res.status(500).json({
      success: false,
      message: '连接失败',
      error: error.message
    });
  }
});

// 发起登录
app.get('/login', async (req, res) => {
  try {
    // 1. 从 New API 获取 OAuth state
    const stateResponse = await axios.get(`${config.newApiUrl}/api/oauth/state`);
    
    if (!stateResponse.data.success) {
      throw new Error('Failed to get OAuth state');
    }
    
    const state = stateResponse.data.data;
    
    // 2. 保存 state 到 session（用于后续验证）
    req.session.oauthState = state;
    
    // 3. 构建授权 URL
    const redirectUri = `${config.newApiUrl}/oauth/oidc`;
    const authUrl = new URL(config.oidcAuthEndpoint);
    authUrl.searchParams.set('client_id', config.oidcClientId);
    authUrl.searchParams.set('redirect_uri', redirectUri);
    authUrl.searchParams.set('response_type', 'code');
    authUrl.searchParams.set('scope', 'openid profile email');
    authUrl.searchParams.set('state', state);
    
    // 4. 重定向到授权页面
    res.redirect(authUrl.toString());
    
  } catch (error) {
    console.error('Login error:', error);
    res.status(500).send(`
      <h1>登录失败</h1>
      <p>错误: ${error.message}</p>
      <a href="/">返回首页</a>
    `);
  }
});

// OAuth 回调处理
// 注意: 实际上 New API 会处理这个回调，这里只是演示
// 如果你想自己处理回调，需要修改 redirect_uri
app.get('/callback', async (req, res) => {
  const { code, state, error } = req.query;
  
  if (error) {
    return res.status(400).send(`
      <h1>OAuth 授权失败</h1>
      <p>错误: ${error}</p>
      <a href="/">返回首页</a>
    `);
  }
  
  // 验证 state
  if (state !== req.session.oauthState) {
    return res.status(403).send(`
      <h1>安全验证失败</h1>
      <p>State 参数不匹配</p>
      <a href="/">返回首页</a>
    `);
  }
  
  // 在实际应用中，你可能需要：
  // 1. 使用 code 交换 access_token
  // 2. 获取用户信息
  // 3. 创建本地会话
  // 但由于 New API 已经处理了这些，我们只需重定向
  
  res.send(`
    <h1>授权成功</h1>
    <p>Authorization Code: ${code}</p>
    <p>New API 正在处理您的登录...</p>
    <script>
      setTimeout(() => {
        window.location.href = '/';
      }, 2000);
    </script>
  `);
});

// 检查登录状态
app.get('/user', async (req, res) => {
  try {
    // 注意: 这需要带上 New API 的 session cookie
    // 在实际应用中，你可能需要使用代理或其他方式
    const response = await axios.get(`${config.newApiUrl}/api/user/self`);
    res.json(response.data);
  } catch (error) {
    res.status(401).json({
      success: false,
      message: '未登录或登录已过期'
    });
  }
});

// 退出登录
app.get('/logout', async (req, res) => {
  req.session.destroy((err) => {
    if (err) {
      console.error('Logout error:', err);
    }
    res.redirect('/');
  });
});

// 健康检查
app.get('/health', (req, res) => {
  res.json({ status: 'ok' });
});

// 错误处理中间件
app.use((err, req, res, next) => {
  console.error(err.stack);
  res.status(500).send(`
    <h1>服务器错误</h1>
    <p>${err.message}</p>
    <a href="/">返回首页</a>
  `);
});

// 启动服务器
app.listen(PORT, () => {
  console.log(`
╔═══════════════════════════════════════════════════╗
║   New API OAuth Example Server                   ║
╠═══════════════════════════════════════════════════╣
║   Server running on: http://localhost:${PORT.toString().padEnd(4)}       ║
║   Environment: ${process.env.NODE_ENV || 'development'.padEnd(11)}                    ║
╠═══════════════════════════════════════════════════╣
║   Configuration:                                  ║
║   - New API URL: ${config.newApiUrl.substring(0, 30).padEnd(30)}  ║
║   - OIDC Client: ${config.oidcClientId.padEnd(30)}  ║
╠═══════════════════════════════════════════════════╣
║   Routes:                                         ║
║   - GET  /           Homepage                     ║
║   - GET  /login      Start OAuth login            ║
║   - GET  /callback   OAuth callback               ║
║   - GET  /test       Test connection              ║
║   - GET  /user       Get user info                ║
║   - GET  /logout     Logout                       ║
╚═══════════════════════════════════════════════════╝
  `);
});

module.exports = app;
