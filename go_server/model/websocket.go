package model

import "time"

// WebsocketEventType 定义WebSocket事件类型
type WebsocketEventType string

const (
	// 客户端发送的事件类型
	EventTypeSendMessage WebsocketEventType = "message_send" // 发送消息
	EventTypeTyping      WebsocketEventType = "typing"       // 输入状态
	EventTypeRead        WebsocketEventType = "read"         // 已读回执

	// 服务器发送的事件类型
	EventTypeMessageReceive WebsocketEventType = "message_receive" // 接收消息
	EventTypeMessageAck     WebsocketEventType = "message_ack"     // 消息确认
	EventTypeDelivery       WebsocketEventType = "delivery"        // 送达回执
	EventTypeError          WebsocketEventType = "error"           // 错误消息
)

// WebSocketMessage WebSocket消息通用格式
type WebSocketMessage struct {
	Type        WebsocketEventType `json:"type"`                    // 消息类型
	ClientID    string             `json:"client_id,omitempty"`     // 客户端ID
	ClientMsgID string             `json:"client_msg_id,omitempty"` // 客户端消息ID
	Timestamp   int64              `json:"ts"`                      // 时间戳
	Version     string             `json:"version"`                 // 版本号
	Sequence    int                `json:"seq,omitempty"`           // 序列号
	Source      string             `json:"src,omitempty"`           // 消息来源
	RequestID   string             `json:"request_id,omitempty"`    // 请求ID
	Payload     interface{}        `json:"payload"`                 // 消息负载
}

// MessageSendPayload 发送消息负载
type MessageSendPayload struct {
	ConversationID uint64              `json:"conversation_id"`       // 会话ID
	Type           string              `json:"type"`                  // 消息类型
	Content        string              `json:"content"`               // 内容
	Attachments    []MessageAttachment `json:"attachments,omitempty"` // 附件
	Mentions       []MessageMention    `json:"mentions,omitempty"`    // @提及
	Metadata       interface{}         `json:"metadata,omitempty"`    // 元数据
}

// MessageAttachment 消息附件
type MessageAttachment struct {
	ID   string `json:"id"`   // 附件ID
	URL  string `json:"url"`  // URL
	Mime string `json:"mime"` // MIME类型
	Size int64  `json:"size"` // 大小
}

// MessageMention 消息@提及
type MessageMention struct {
	UserID string `json:"user_id"` // 用户ID
	Offset int    `json:"offset"`  // 偏移量
	Length int    `json:"length"`  // 长度
}

// MessageAckPayload 消息确认负载
type MessageAckPayload struct {
	ConversationID uint64 `json:"conversation_id"` // 会话ID
	ServerMsgID    uint64 `json:"server_msg_id"`   // 服务端消息ID
	Status         string `json:"status"`          // 状态
	ServerTS       int64  `json:"server_ts"`       // 服务器时间戳
}

// MessageReceivePayload 接收消息负载
type MessageReceivePayload struct {
	ID             uint64              `json:"id"`                    // 消息ID
	ConversationID uint64              `json:"conversation_id"`       // 会话ID
	SenderID       uint64              `json:"sender_id"`             // 发送者ID
	Type           string              `json:"type"`                  // 类型
	Content        string              `json:"content"`               // 内容
	CreatedAt      time.Time           `json:"created_at"`            // 创建时间
	Attachments    []MessageAttachment `json:"attachments,omitempty"` // 附件
}

// ReadReceiptPayload 已读回执负载
type ReadReceiptPayload struct {
	ConversationID uint64 `json:"conversation_id"` // 会话ID
	ServerMsgID    uint64 `json:"server_msg_id"`   // 服务端消息ID
	ReaderID       string `json:"reader_id"`       // 阅读者ID
	ReadTS         int64  `json:"read_ts"`         // 阅读时间戳
}

// TypingStatusPayload 输入状态负载
type TypingStatusPayload struct {
	ConversationID uint64 `json:"conversation_id"` // 会话ID
	UserID         string `json:"user_id"`         // 用户ID
	Typing         bool   `json:"typing"`          // 是否正在输入
}

// ErrorPayload 错误消息负载
type ErrorPayload struct {
	Code    string `json:"code"`             // 错误代码
	Message string `json:"message"`          // 错误消息
	Detail  string `json:"detail,omitempty"` // 详细信息
}
