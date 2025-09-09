# 聊天应用前端

这是一个基于 Vue 3 + Element Plus 的现代聊天应用前端，实现了完整的即时通讯功能。

## 功能特性

### 🔐 用户认证
- 用户注册/登录
- JWT Token 认证
- 自动登录状态保持

### 👥 好友管理
- 搜索用户
- 发送好友请求
- 接受/拒绝好友请求
- 好友列表管理
- 删除好友

### 💬 即时通讯
- 实时 WebSocket 连接
- 文本消息发送
- 文件/图片上传分享
- 消息状态显示（发送中/已发送/已读）
- 支持 @提及功能
- 消息历史记录

### 🏠 会话管理
- 创建私聊/群聊
- 会话列表显示
- 未读消息提醒
- 会话切换

## 技术栈

- **框架**: Vue 3 (Composition API)
- **UI 组件**: Element Plus
- **状态管理**: Pinia
- **路由**: Vue Router 4
- **HTTP 客户端**: Axios
- **构建工具**: Vite
- **实时通信**: WebSocket

## 开发指南

### 安装依赖
```bash
npm install
```

### 启动开发服务器
```bash
npm run dev
```

### 构建生产版本
```bash
npm run build
```

## 核心特性说明

### 状态管理
使用 Pinia 管理应用状态，包括：
- 用户认证状态（Token、用户信息）
- 聊天状态（会话列表、消息记录、WebSocket 连接）

### WebSocket 连接
- 自动连接管理
- 断线重连
- 消息确认机制
- 实时消息推送

### 消息扩展支持
- 支持 attachments（附件）
- 支持 mentions（@提及）
- 支持 metadata（元数据）
- 兼容多种消息类型（文本、图片、文件）

## 环境配置

需要确保后端服务运行在 `http://localhost:8080`，如需修改请更新 `src/api/chat.js` 中的 `baseURL` 配置。

WebSocket 连接地址为 `ws://localhost:8080/ws`，需要传递有效的 JWT Token。

Learn more about IDE Support for Vue in the [Vue Docs Scaling up Guide](https://vuejs.org/guide/scaling-up/tooling.html#ide-support).
