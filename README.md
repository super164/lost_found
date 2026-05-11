# 校园失物招领平台（Vue + Go 全栈版）

一个面向高校师生的校园失物招领平台，支持失物/招领信息发布与查询、管理员后台管理、站内聊天（轮询拉取）等功能。

## 功能概览

- 登录/注册（JWT）
- 失物/招领信息：列表、搜索/筛选、详情、发布、编辑/删除（本人或管理员）
- 个人中心：查看我的发布、删除
- 管理员后台：
  - 用户管理：创建、禁用/启用、重置密码、删除、角色变更（会强制旧 token 失效）
  - 信息管理：查看、编辑、删除
- 站内消息/聊天：
  - 详情页可对发布者发起聊天
  - “消息”页可看到与自己相关的会话列表
  - 聊天采用轮询方式拉取新消息（默认 3 秒刷新一次）

## 技术栈

**前端**
- Vue 3（Vue CLI）
- vue-router@4
- Element Plus

**后端**
- Go + Gin
- Gorm
- SQLite（使用 pure-go driver，无需 cgo）
- JWT 鉴权（tokenVersion 支持强制下线）

## 目录结构

```
lost-found/
  frontend/                # Vue 前端
  backend/                 # Go 后端（MVC 风格）
    cmd/server/            # 启动入口
    internal/
      controllers/         # Controller
      models/              # Model
      routes/              # 路由注册
      middleware/          # 鉴权/权限中间件
      database/            # DB 连接与迁移
      seed/                # 初始化数据
      config/              # 环境变量配置
```

## 快速开始（本地开发）

### 1) 启动后端

```bash
cd backend
go mod tidy
go run ./cmd/server
```

默认监听：`http://localhost:8081`

### 2) 启动前端

```bash
cd frontend
npm install
npm run serve
```

默认访问：`http://localhost:8080`

前端已在 `frontend/vue.config.js` 配置代理：`/api -> http://localhost:8081`。

## 默认账号

后端启动时会自动写入两条种子用户（见 `backend/internal/seed`）：

- 管理员：admin / admin123
- 普通用户：user / 123456

## 鉴权与强制下线说明

- 登录成功后后端返回 JWT，前端保存到 `localStorage.token`
- 前端请求接口时带 `Authorization: Bearer <token>`
- 后端每次鉴权都会校验：
  - 用户是否存在（被删除直接返回 401）
  - 用户是否被禁用（返回 403）
  - tokenVersion 是否匹配（管理员禁用/改角色/重置密码会 bump tokenVersion，使旧 token 立即失效）
- 前端统一请求封装会在 401/403 时清理本地登录态并跳转登录页

## 主要接口（摘要）

认证：
- `POST /api/auth/register`
- `POST /api/auth/login`
- `GET  /api/auth/me`

信息：
- `GET    /api/posts`（支持 `type/q/mine` 参数）
- `POST   /api/posts`
- `GET    /api/posts/:id`
- `PUT    /api/posts/:id`
- `DELETE /api/posts/:id`

聊天/消息：
- `GET  /api/chats/rooms`（会话列表）
- `GET  /api/chats/messages?post_id=xx&peer_id=xx`
- `POST /api/chats/messages`

管理员：
- `GET    /api/admin/users`
- `POST   /api/admin/users`
- `PATCH  /api/admin/users/:id`
- `DELETE /api/admin/users/:id`
- `GET    /api/admin/posts`

## 环境变量

后端支持以下环境变量（可选）：

- `PORT`：后端端口（默认 8081）
- `DB_PATH`：SQLite 数据库文件路径（默认 `./data.db`）
- `JWT_SECRET`：JWT 密钥（默认 `dev-secret`，生产环境务必修改）

## 说明

- 当前聊天为“轮询拉取”实现（非 WebSocket），对话双方打开聊天页后可在轮询刷新中看到新消息。
- 如需升级为真正实时聊天，可在后端增加 WebSocket/SSE 推送，并在前端改为实时订阅。
