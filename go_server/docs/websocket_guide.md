# WebSocket 实时聊天接口开发指南

## 概述

本指南基于 go_server 实现，详细说明后端 WebSocket 协议、消息类型、字段定义及最佳实践。

---

## 连接建立

### 连接地址
```
ws://<服务端地址>/ws?token=<JWT令牌>&client_id=<客户端唯一标识>
```

#### 参数说明
- `token`：必填，JWT 认证令牌，后端校验并注入 user_id
- `client_id`：可选，客户端唯一标识（建议每设备唯一）

#### 连接示例（JavaScript）
```javascript
const token = "...";
const clientId = "web-" + Date.now();
const socket = new WebSocket(`ws://api.example.com/ws?token=${token}&client_id=${clientId}`);

socket.onopen = () => console.log("WebSocket连接已建立");
socket.onmessage = (event) => {
  const msg = JSON.parse(event.data);
  console.log("收到消息:", msg);
};
socket.onclose = (event) => console.log("连接关闭", event.code, event.reason);
socket.onerror = (error) => console.error("WebSocket错误", error);
```

---

## 消息通用格式

所有消息均为 UTF-8 编码 JSON，结构如下：
```json
{
  "type": "消息类型",
  "client_id": "设备ID",
  "client_msg_id": "客户端消息ID",
  "ts": 1690000000000,
  "version": "1.0",
  "seq": 1,
  "src": "user_123",
  "request_id": "req-20250907-abc",
  "payload": { ... }
}
```

---

## 消息类型一览

| 类型 | 方向 | 说明 |
|------|------|------|
| message_send | 客户端→服务器 | 发送消息 |
| typing | 客户端→服务器 | 输入状态 |
| read | 客户端→服务器 | 已读回执 |
| message_receive | 服务器→客户端 | 推送新消息 |
| message_ack | 服务器→客户端 | 消息确认 |
| delivery | 服务器→客户端 | 送达回执 |
| error | 服务器→客户端 | 错误消息 |
| conversation_new | 服务器→客户端 | 新会话通知 |
| conversation_update | 服务器→客户端 | 会话变更通知 |
| friend_request | 服务器→客户端 | 好友请求 |
| friend_request_result | 服务器→客户端 | 好友请求结果 |

---

## 主要消息类型与示例

### 1. 发送消息（message_send）
```json
{
  "type": "message_send",
  "client_id": "device-01",
  "client_msg_id": "c123e4567-e89b-12d3-a456-426614174000",
  "ts": 1690000000000,
  "version": "1.0",
  "payload": {
    "conversation_id": 123,
    "type": "text",
    "content": "你好，这是一条测试消息",
    "attachments": [
      { "id": "a1", "url": "https://example.com/img.png", "mime": "image/png", "size": 12345 }
    ],
    "mentions": [ { "user_id": "u45", "offset": 6, "length": 4 } ],
    "metadata": { "edited": false, "priority": "normal" }
  }
}
```

### 2. 消息确认（message_ack）
```json
{
  "type": "message_ack",
  "client_msg_id": "c123e4567-e89b-12d3-a456-426614174000",
  "ts": 1690000000100,
  "version": "1.0",
  "payload": {
    "conversation_id": 123,
    "server_msg_id": 789,
    "status": "accepted",
    "server_ts": 1690000000100
  }
}
```

### 3. 推送新消息（message_receive）
```json
{
  "type": "message_receive",
  "ts": 1690000000200,
  "version": "1.0",
  "src": "u_sender",
  "payload": {
    "id": 789,
    "conversation_id": 123,
    "sender_id": 456,
    "type": "text",
    "content": "你好，这是一条测试消息",
    "created_at": "2025-09-07T12:34:56Z",
    "attachments": []
  }
}
```

### 4. 送达回执（delivery）
```json
{
  "type": "delivery",
  "ts": 1690000000250,
  "version": "1.0",
  "payload": {
    "conversation_id": 123,
    "server_msg_id": 789,
    "delivered_to": ["u45", "u46"],
    "delivered_ts": 1690000000250
  }
}
```

### 5. 已读回执（read）
```json
{
  "type": "read",
  "ts": 1690000000300,
  "version": "1.0",
  "payload": {
    "conversation_id": 123,
    "server_msg_id": 789,
    "reader_id": "u_reader",
    "read_ts": 1690000000300
  }
}
```

### 6. 输入状态（typing）
```json
{
  "type": "typing",
  "ts": 1690000000400,
  "version": "1.0",
  "payload": {
    "conversation_id": 123,
    "user_id": "u_45",
    "typing": true
  }
}
```

### 7. 错误消息（error）
```json
{
  "type": "error",
  "client_msg_id": "c123e4567-e89b-12d3-a456-426614174000",
  "ts": 1690000000500,
  "version": "1.0",
  "request_id": "req-20250907-abc123",
  "payload": {
    "code": "MESSAGE_TOO_LARGE",
    "message": "消息内容过大",
    "detail": "attachment size 10485760 exceeds allowed 5242880"
  }
}
```

### 8. 新会话通知（conversation_new）
```json
{
  "type": "conversation_new",
  "ts": 1690000001000,
  "version": "1.0",
  "payload": {
    "conversation_id": 456,
    "type": "group",
    "title": "项目讨论组",
    "owner_id": 123,
    "participants": [123, 456, 789],
    "created_at": "2025-09-07T10:00:00Z"
  }
}
```

### 9. 会话变更通知（conversation_update）
```json
{
  "type": "conversation_update",
  "ts": 1690000002000,
  "version": "1.0",
  "payload": {
    "conversation_id": 456,
    "update_type": "title_change",
    "update_data": { "title": "新项目组" },
    "updated_at": "2025-09-07T10:05:00Z"
  }
}
```

### 10. 好友请求通知（friend_request）
```json
{
  "type": "friend_request",
  "ts": 1690000003000,
  "version": "1.0",
  "payload": {
    "request_id": 1001,
    "from_user": {"id": 123, "nickname": "Alice"},
    "to_user": {"id": 456, "nickname": "Bob"},
    "message": "加个好友吧",
    "status": "pending",
    "created_at": "2025-09-07T10:10:00Z",
    "request_type": "new"
  }
}
```

### 11. 好友请求结果通知（friend_request_result）
```json
{
  "type": "friend_request_result",
  "ts": 1690000004000,
  "version": "1.0",
  "payload": {
    "request_id": 1001,
    "result": "accepted",
    "user": {"id": 456, "nickname": "Bob"},
    "timestamp": "2025-09-07T10:12:00Z"
  }
}
```

---

## 字段说明

- `type`：消息类型（见上表）
- `client_id`：客户端唯一标识，支持多设备
- `client_msg_id`：客户端消息ID，建议每条消息唯一，支持幂等
- `ts`：时间戳（毫秒）
- `version`：协议版本
- `seq`：序列号，部分场景用于消息顺序
- `src`：消息来源用户ID
- `request_id`：请求ID，便于追踪和排查
- `payload`：具体消息内容，结构随 type 变化

---

## 最佳实践

- 客户端每条消息生成唯一 `client_msg_id`，避免重复处理
- 断线后建议指数退避重连，重连后拉取离线消息（REST API）
- 附件建议通过 REST API 上传，仅在 WebSocket 消息中引用 URL
- 服务端自动管理多设备连接，推送消息到所有活跃客户端
- 所有消息内容均为 UTF-8 编码的 JSON

---

## 安全建议

1. WebSocket 连接必须通过有效 JWT 令牌认证
2. 生产环境建议使用 WSS 协议（WebSocket Secure）
3. 敏感信息（如密码）不应通过 WebSocket 发送
4. 实现速率限制，防止洪水攻击
5. 建议限制跨域来源

---

## 典型流程

1. 客户端建立 WebSocket 连接
2. 客户端发送 `message_send` 消息
3. 服务器响应 `message_ack` 确认
4. 服务器向会话其他成员推送 `message_receive` 消息
5. 接收方客户端显示新消息
6. 接收方客户端发送 `read` 消息表示已读
7. 服务器将已读状态广播给会话其他成员

---

## 注意事项

- 客户端应合理处理网络波动和断连
- 重要消息建议本地存储和发送状态跟踪
- 大型附件通过 REST API 上传，仅在 WebSocket 消息中包含引用
