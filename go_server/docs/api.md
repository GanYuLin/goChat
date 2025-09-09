# RESTful API 文档

通用说明：所有需要鉴权的接口请在 Header 加入 Authorization: Bearer <token>。错误格式统一为：

```json
{ "code": <int>, "message": "<string>", "data": <any?> }
```

状态码映射（示例）：
- 200 OK 成功
- 201 Created 资源创建成功
- 400 Bad Request 参数错误
- 401 Unauthorized 鉴权失败
- 403 Forbidden 权限不足
- 404 Not Found 未找到
- 500 Internal Server Error 服务器错误

## 鉴权 / 用户
## 基础信息
- **Base URL**: `https://api.petsocial.com/v1`
- **认证方式**: JWT Token (Bearer Token)
- **响应格式**: JSON

## 认证接口

### 1. 发送验证码
**POST** `/auth/send-code`

请求参数:
```json
{
  "phone_number": "13800138000",
  "type": "login" // 或 "register"
}
```

响应:
```json
{
  "success": true,
  "message": "验证码已发送"
}
```

### 2. 登录/注册
**POST** `/auth/login`

请求参数:
```json
{
  "phone_number": "13800138000",
  "code": "123456"
}
```

响应:
```json
{
  "code": 0,
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "宠物爱好者",
      "avatar_url": "https://example.com/avatar.jpg",
      "is_expert": false,
      "follow_count": 248,
      "follower_count": 1200,
      "post_count": 356
    }
  }
}

### POST /user/register
注册新用户

请求体 (application/json):
```json
{
  "nickname": "alice",
  "password": "password123",
  "email": "a@example.com",
  "avatar": "https://.../avatar.png"
}
```

响应:
201 Created
```json
{
  "code": 0,
  "message": "created",
  "data": {
    "user": {
      "id": 1,
      "user_id": "u_abc123",
      "nickname": "alice",
      "avatar": "https://.../avatar.png",
      "created_at": "2025-09-01T12:00:00Z"
    }
  }
}
```

说明：服务端负责对 `password` 做安全哈希（bcrypt/argon2）；文档中应避免鼓励客户端做不安全的哈希流程。

错误示例：
- 400 Bad Request: 参数校验不通过（nickname 空、密码过短等）
- 409 Conflict: 昵称或邮箱已存在（返回 { "code": 4091, "message": "NICKNAME_TAKEN" }）

### POST /user/login
登录，返回 JWT

请求体 (application/json):
```json
{ "nickname": "alice", "password": "password123" }
```

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "access_token": "<jwt>",
    "expires_in": 3600,
    "refresh_token": "<refresh-token-optional>",
    "user": { "user_id": "u_abc123", "nickname": "alice", "avatar": "..." }
  }
}
```

说明：access_token 含 exp，客户端应在临近过期时使用 refresh_token 或重登录获取新 token。登录接口应做登录速率限制与失败计数防爆破。

错误：401 Unauthorized（凭证错误）

### GET /user/profile
受保护接口，返回当前用户信息

Header: Authorization: Bearer <token>

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "user": {
      "user_id": "u_abc123",
      "nickname": "alice",
      "email": "a@example.com",
      "avatar": "https://.../avatar.png",
      "created_at": "2025-09-01T12:00:00Z"
    }
  }
}
```

可选项：支持 `?fields=` 指定返回字段以减小 payload。

### GET /user/search?keyword=alice&limit=20
搜索用户（按昵称/邮箱/手机号模糊匹配）

参数:
- keyword (必填)
- limit (可选, 默认20)

返回（分页示例）：
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "users": [ { "user_id": "u_abc123", "nickname": "alice", "avatar": "..." } ],
    "limit": 20,
    "offset": 0,
    "total": 123
  }
}
```

说明：接口应对频繁搜索做限流，并视权限决定是否返回邮箱/手机号等敏感字段。

### POST /friends/request
发送好友请求

请求体:
```json
{ "to_user_id": "<user_id>", "message": "hi, 我是xxx" }
```

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": { "request_id": 123 }
}
```

注意：当重复向同一用户发送请求时应返回 409 Conflict 或现有 request 的状态（避免重复记录）。

### GET /friends/requests
获取当前用户的好友请求列表（包括收到与发出的）

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "requests": [ { "id": 123, "from_user": {"user_id":"u_1","nickname":"bob"}, "to_user": {"user_id":"u_2","nickname":"alice"}, "status": "pending", "created_at": "..." } ]
  }
}
```

### POST /friends/:id/accept
接受好友请求（:id 为请求记录 id）

响应:
200 OK
```json
{ "code": 0, "message": "accepted" }
```

注意：只有请求的被邀请方可接受；实现时需在事务中创建 friend 记录并删除请求记录。

### POST /friends/:id/reject
拒绝/删除好友请求

响应:
200: { "message": "rejected" }

### GET /friends
获取好友列表

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "friends": [ { "user_id": "u_1", "nickname": "bob", "remark": "同事", "since": "2024-01-01T00:00:00Z" } ]
  }
}
```

建议：支持分页与按字母或 online 状态排序。删除好友返回 204 No Content 或 200 带 message。

### DELETE /friends/:friend_id
删除/拉黑好友（视实现而定）

响应:
200: { "message": "deleted" }

## 会话 / 会话列表

### GET /api/v1/conversations?limit=20&cursor=xxx
获取会话列表（示例设计，当前仓库未实现）

响应: 200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "conversations": [
      {
        "id": 123,
        "type": "single",
        "title": "",
        "last_message": { "id": 456, "type":"text", "content":"hello", "sender_id":"u_1", "created_at":"..." },
        "unread_count": 2,
        "muted": false,
        "updated_at": "2025-09-01T12:00:00Z"
      }
    ],
    "next_cursor": "2025-09-01T12:00:00Z"
  }
}
```

注意：会话列表应只返回与当前用户相关的会话；next_cursor 建议使用会话的 updated_at 或 last_message_id 做 cursor，以支持增量加载。

### POST /api/v1/conversations
创建会话（单聊/群聊，当前实现以 conversations 表设计为准）

请求体:
```json
{ "type": "single|group", "participant_ids": ["uid1","uid2"], "title": "群名" }
```

响应:
201: { "conversation": { ... } }

## 消息

### GET /api/v1/conversations/:id/messages?limit=30&cursor=<cursor>
获取会话消息历史（分页，cursor-based）

响应:
200: { "messages": [...], "next_cursor": "..." }

### POST /api/v1/conversations/:id/messages
通过 REST 发送消息（可作为回退方案）

请求体:
```json
{
  "type": "text|image|file",
  "content": "hello",
  "client_msg_id": "optional-client-id-for-idempotency",
  "extra": null
}
```

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "message": {
      "id": 12345,
      "conversation_id": 123,
      "sender_id": "u_abc123",
      "type": "text",
      "content": "hello",
      "client_msg_id": "optional-client-id-for-idempotency",
      "created_at": "2025-09-01T12:00:00Z"
    }
  }
}
```

错误/注意：当传入相同 `client_msg_id` 时应返回相同 message（幂等），若 conversation 不存在则返回 4004/404。

### GET /chat/conversations/:id/messages?limit=50&cursor=123
获取会话消息历史（受保护，基于 cursor 的分页）

参数说明：cursor 为消息 id，返回小于 cursor 的较旧消息；若不传 cursor 则返回最新 N 条。

响应:
200 OK
```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "messages": [
      { "id": 789, "conversation_id":123, "sender_id":"u_1", "type":"text", "content":"hello", "created_at":"..." }
    ],
    "next_cursor": 456,
    "has_more": false
  }
}
```
## 附件上传

### POST /api/v1/uploads
multipart/form-data, file 字段

响应:
201 Created
```json
{
  "code": 0,
  "message": "ok",
  "data": { "id": 123, "url": "https://...", "mime": "image/png", "size": 12345 }
}
```

建议：对于大文件使用预签名直传（signed URL），并在服务端对 mime/size 做限制，返回明确错误码（4007 UNSUPPORTED_MEDIA_TYPE / 4006 MESSAGE_TOO_LARGE 或 413）。

## 错误码（示例）
- 1001: AUTH_FAILED
- 2001: NOT_FOUND
- 3001: RATE_LIMIT
- 4001: INVALID_PAYLOAD

## 扩展说明
- 推荐在生产环境启用 HTTPS。
- 对于 WebSocket 连接，应在连接握手时校验 token（例如 ws://host/ws?token=<jwt>），并在服务端进行解析与校验。
- 建议实现刷新 token 机制与短期 access token 策略。

## 会话与聊天（Chat API）

说明：以下 REST 接口为聊天功能的回退/管理接口，实时消息应通过 WebSocket 推送（见下文）。所有接口均需在 Header 中带上 `Authorization: Bearer <token>`（需要鉴权的端点会标注）。

### POST /chat/conversations
创建会话（受保护）

Header: Authorization: Bearer <token>

请求体 (application/json):
```json
{
  "type": "single|group",
  "title": "群名称，可选",
  "participant_ids": ["user_id1","user_id2"]
}
```

响应:
201 Created
```json
{ "conversation": { "id": 123, "type": "single", "title":"", "owner_id": 1, "created_at": "..." } }
```

### GET /chat/conversations?limit=50
获取当前用户会话列表（受保护）

请求参数：limit（可选，默认50）

响应示例:
200 OK
```json
{ "conversations": [ { "id":123, "type":"single", "title":"", "last_message_id":456, "updated_at":"..." } ] }
```

建议：会话列表应返回每个会话的 last_message（或 last_message_id）与 unread_count，以便客户端快速渲染。

### POST /chat/conversations/:id/messages
通过 REST 向会话发送消息（受保护，作为回退方案）

请求体 (application/json):
```json
{ "type": "text|image|file", "content": "消息文本或附件引用", "extra": null }
```

响应:
200 OK
```json
{ "message": { "id": 789, "conversation_id":123, "sender_id":1, "type":"text", "content":"hello", "created_at":"..." } }
```

### GET /chat/conversations/:id/messages?limit=50&cursor=123
获取会话消息历史（受保护，基于 cursor 的分页）

参数说明：cursor 为消息 id，返回小于 cursor 的较旧消息；若不传 cursor 则返回最新 N 条。

响应:
200 OK
```json
{ "messages": [ { "id": 789, "conversation_id":123, "sender_id":1, "type":"text", "content":"hello", "created_at":"..." } ], "next_cursor": 456 }
```

### POST /chat/conversations/:id/read
上报已读（受保护）

请求体:
```json
{ "message_id": 789 }
```

响应: 200 OK { "message": "marked" }

### WebSocket（实时消息）
推荐在 `/ws` 或 `/chat/ws` 路径上使用 WebSocket 协议，握手阶段通过 `token` 参数或 `Authorization` 头做鉴权（例如： ws://host/ws?token=<jwt> ）。

基本消息信封（JSON）规范与示例

所有 WebSocket 消息建议使用统一信封（envelope），包含 routing/trace/幂等/版本控制等元信息，payload 根据 type 具体定义。

信封通用字段说明：
- type: 消息类型（message_send, message_ack, delivery, read, typing, error 等）
- client_id: 客户端实例 id（可选，用于多设备区分）
- client_msg_id: 客户端生成的消息 id（用于幂等），字符串
- ts: 客户端时间戳（毫秒）
- version: 协议版本，便于兼容
- seq: 可选的序列号，用于保持发送顺序
- src: 发送方用户 id 或 token 中解析的 user_id（可选，服务端通常填充）
- payload: 与 type 相关的具体负载对象

示例 — message_send（客户端发送一条文本或带附件的消息）：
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
    "content": "hello",
    "attachments": [
      { "id": "a1", "url": "https://.../img.png", "mime": "image/png", "size": 12345 }
    ],
    "mentions": [ { "user_id": "u45", "offset": 6, "length": 4 } ],
    "metadata": { "edited": false, "priority": "normal" }
  }
}
```

示例 — message_ack（服务端对 client_msg_id 的确认，包含服务器分配的 message_id 与时间）：
```json
{
  "type": "message_ack",
  "client_msg_id": "c123e4567-e89b-12d3-a456-426614174000",
  "ts": 1690000000100,
  "payload": {
    "conversation_id": 123,
    "server_msg_id": 789,
    "status": "accepted",
    "server_ts": 1690000000100
  }
}
```

示例 — delivery（送达回执，通知消息在某设备或用户已送达）：
```json
{
  "type": "delivery",
  "client_msg_id": "c123e4567-e89b-12d3-a456-426614174000",
  "ts": 1690000000200,
  "payload": { "conversation_id": 123, "server_msg_id": 789, "delivered_to": ["u45","u46"], "delivered_ts": 1690000000200 }
}
```

示例 — read（已读回执，表明某个用户已读到某 message_id）：
```json
{
  "type": "read",
  "ts": 1690000000300,
  "payload": { "conversation_id": 123, "server_msg_id": 789, "reader_id": "u45", "read_ts": 1690000000300 }
}
```

示例 — typing（输入中态）：
```json
{
  "type": "typing",
  "ts": 1690000000400,
  "payload": { "conversation_id": 123, "user_id": "u45", "typing": true }
}
```

示例 — error（通用错误消息回传）：

新的统一 error envelope 结构采用顶层的 `type: "error"`，并在 `error` 字段中返回更语义化的 code/message，同时会携带 `request_id`（由服务端在握手或中间件中生成）以便端侧和后端定位问题。示例：

```json
{
  "type": "error",
  "request_id": "req-20250903-abc123",
  "error": {
    "code": "MESSAGE_TOO_LARGE",
    "message": "attachment exceeds limit",
    "detail": "attachment size 10485760 exceeds allowed 5242880"
  }
}
```

说明：
- `request_id`：可选但强烈建议服务端在响应中包含，用于请求链路追踪与排查。
- `error.code`：实现上可以是字符串常量或数值编码；当前服务器实现倾向使用语义化字符串（例如 `sender_not_in_conversation`、`MESSAGE_TOO_LARGE` 等），客户端应兼容处理字符串或数字类型的 code。
- `error.detail`：可选，包含用于排查的机器友好信息，避免泄露敏感数据。

设计与实现建议（要点）：
- 幂等性：客户端必须对要发送的每条消息生成唯一 `client_msg_id`；服务端在收到重复 `client_msg_id` 时应返回相同的 `message_ack`，避免重复入库。
- ACK 与可靠性：客户端发送后等待 `message_ack`，在超时后可重发（带相同 client_msg_id）。服务端在处理完后应尽快回复 `message_ack` 并把消息推送给会话内其它在线成员。
- offline 与拉取：离线用户的消息应落库，客户端重连或拉取时通过 REST /chat/conversations/:id/messages 获取未读消息。
- 签名与安全：敏感场景可对 payload 做签名（HMAC）或使用端到端加密，信封内可加入 `signature` 字段与 `alg` 描述。
- 扩展性：payload 为对象，按 type 扩展字段；建议保留 `metadata` 字段用于自定义扩展而不影响协议兼容性。

以上规范可作为 WebSocket 通信的基础协议示例，实际生产环境可根据需要扩展字段（如 qos、ttl、priority、device_id 等）。

常见类型：
- message_send: 客户端发送消息，服务端返回 message_ack 并分发给接收方
- message_ack: 服务端对客户端发送的消息给予 ACK，包含 server message id
- delivery/read: 送达与已读回执，同步给其他参与方
- typing: 输入中状态

幂等与 ACK：客户端应为每条发送消息生成唯一 clientMsgId（id 字段），以便服务端在重复发送时能识别并保证幂等性；收到 `message_ack` 后更新本地消息状态。

离线处理：服务器应保存离线消息并在客户端重连或通过 REST 拉取未读消息。

错误码（chat 相关示例）
- 4004: INVALID_CONVERSATION_ID
- 4005: NOT_PARTICIPANT
- 4006: MESSAGE_TOO_LARGE
- 4007: UNSUPPORTED_MEDIA_TYPE

