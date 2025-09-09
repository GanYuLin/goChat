package service

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"go_server/model"

	"github.com/gorilla/websocket"
)

// WebSocketService 处理WebSocket连接和实时消息
type WebSocketService struct {
	// 所有活跃连接的映射 (key: user_id)
	clients map[uint64][]*WebSocketClient
	// 连接的互斥锁
	clientsMutex sync.RWMutex
	// 其他依赖服务
	chatService *ChatService
}

// WebSocketClient 表示单个WebSocket客户端连接
type WebSocketClient struct {
	Conn      *websocket.Conn
	UserID    uint64
	ClientID  string // 客户端唯一标识符（例如设备ID）
	SendChan  chan []byte
	closeChan chan struct{}
}

// WebSocketMessage WebSocket消息的通用格式
type WebSocketMessage struct {
	Type        string      `json:"type"`                    // 消息类型
	ClientID    string      `json:"client_id,omitempty"`     // 客户端ID（设备标识）
	ClientMsgID string      `json:"client_msg_id,omitempty"` // 客户端消息ID（用于幂等）
	Timestamp   int64       `json:"ts"`                      // 时间戳（毫秒）
	Version     string      `json:"version"`                 // 协议版本
	Seq         int         `json:"seq,omitempty"`           // 序列号（可选）
	Source      string      `json:"src,omitempty"`           // 消息来源用户ID
	RequestID   string      `json:"request_id,omitempty"`    // 请求ID（用于追踪）
	Payload     interface{} `json:"payload"`                 // 具体消息内容
}

// 消息类型常量
const (
	// 客户端到服务器的消息类型
	MessageTypeSend   = "message_send" // 发送消息
	MessageTypeTyping = "typing"       // 输入中状态
	MessageTypeRead   = "read"         // 已读回执

	// 服务器到客户端的消息类型
	MessageTypeReceive             = "message_receive"       // 接收消息
	MessageTypeAck                 = "message_ack"           // 消息确认
	MessageTypeDelivery            = "delivery"              // 送达回执
	MessageTypeError               = "error"                 // 错误消息
	MessageTypeConversationNew     = "conversation_new"      // 新会话创建通知
	MessageTypeConversationUpdate  = "conversation_update"   // 会话更新通知
	MessageTypeFriendRequest       = "friend_request"        // 好友请求通知
	MessageTypeFriendRequestResult = "friend_request_result" // 好友请求处理结果通知
)

// 消息负载类型定义

// MessageSendPayload 发送消息负载
type MessageSendPayload struct {
	ConversationID uint64       `json:"conversation_id"`       // 会话ID
	Type           string       `json:"type"`                  // 消息类型（text,image,file等）
	Content        string       `json:"content"`               // 消息内容
	Attachments    []Attachment `json:"attachments,omitempty"` // 附件列表
	Mentions       []Mention    `json:"mentions,omitempty"`    // @用户列表
	Metadata       interface{}  `json:"metadata,omitempty"`    // 元数据
}

// Attachment 附件信息
type Attachment struct {
	ID   string `json:"id"`   // 附件ID
	URL  string `json:"url"`  // 附件URL
	Mime string `json:"mime"` // MIME类型
	Size int64  `json:"size"` // 大小（字节）
}

// Mention @用户信息
type Mention struct {
	UserID string `json:"user_id"` // 被@的用户ID
	Offset int    `json:"offset"`  // 在文本中的位置
	Length int    `json:"length"`  // 长度
}

// MessageAckPayload 消息确认负载
type MessageAckPayload struct {
	ConversationID uint64 `json:"conversation_id"` // 会话ID
	ServerMsgID    uint64 `json:"server_msg_id"`   // 服务器消息ID
	Status         string `json:"status"`          // 状态（accepted,rejected）
	ServerTS       int64  `json:"server_ts"`       // 服务器时间戳
}

// DeliveryPayload 送达回执负载
type DeliveryPayload struct {
	ConversationID uint64   `json:"conversation_id"` // 会话ID
	ServerMsgID    uint64   `json:"server_msg_id"`   // 服务器消息ID
	DeliveredTo    []string `json:"delivered_to"`    // 送达用户ID列表
	DeliveredTS    int64    `json:"delivered_ts"`    // 送达时间戳
}

// ReadPayload 已读回执负载
type ReadPayload struct {
	ConversationID uint64 `json:"conversation_id"` // 会话ID
	ServerMsgID    uint64 `json:"server_msg_id"`   // 服务器消息ID
	ReaderID       string `json:"reader_id"`       // 已读用户ID
	ReadTS         int64  `json:"read_ts"`         // 已读时间戳
}

// TypingPayload 输入中状态负载
type TypingPayload struct {
	ConversationID uint64 `json:"conversation_id"` // 会话ID
	UserID         string `json:"user_id"`         // 用户ID
	Typing         bool   `json:"typing"`          // 是否在输入
}

// ErrorPayload 错误消息负载
type ErrorPayload struct {
	Code    string `json:"code"`             // 错误代码
	Message string `json:"message"`          // 错误消息
	Detail  string `json:"detail,omitempty"` // 详细信息
}

// ConversationNewPayload 新会话创建通知负载
type ConversationNewPayload struct {
	ConversationID   uint64                 `json:"conversation_id"`             // 会话ID
	Type             string                 `json:"type"`                        // 会话类型 single/group
	Title            string                 `json:"title"`                       // 会话标题
	OwnerID          uint64                 `json:"owner_id"`                    // 创建者ID
	Participants     []uint64               `json:"participants"`                // 参与者ID列表
	CreatedAt        string                 `json:"created_at"`                  // 创建时间
	ConversationData map[string]interface{} `json:"conversation_data,omitempty"` // 完整会话数据
}

// ConversationUpdatePayload 会话更新通知负载
type ConversationUpdatePayload struct {
	ConversationID uint64                 `json:"conversation_id"` // 会话ID
	UpdateType     string                 `json:"update_type"`     // 更新类型：title_change, participant_add, participant_remove等
	UpdateData     map[string]interface{} `json:"update_data"`     // 更新数据
	UpdatedAt      string                 `json:"updated_at"`      // 更新时间
}

// FriendRequestPayload 好友请求通知负载
type FriendRequestPayload struct {
	RequestID   uint64                 `json:"request_id"`   // 请求ID
	FromUser    map[string]interface{} `json:"from_user"`    // 发送方用户信息
	ToUser      map[string]interface{} `json:"to_user"`      // 接收方用户信息
	Message     string                 `json:"message"`      // 验证消息
	Status      string                 `json:"status"`       // 状态：pending, accepted, rejected
	CreatedAt   string                 `json:"created_at"`   // 创建时间
	RequestType string                 `json:"request_type"` // 请求类型：new, accept, reject
}

// FriendRequestResultPayload 好友请求处理结果通知负载
type FriendRequestResultPayload struct {
	RequestID uint64                 `json:"request_id"` // 请求ID
	Result    string                 `json:"result"`     // 结果：accepted, rejected
	User      map[string]interface{} `json:"user"`       // 处理请求的用户信息
	Timestamp string                 `json:"timestamp"`  // 处理时间
}

// NewWebSocketService 创建WebSocket服务
func NewWebSocketService(chatService *ChatService) *WebSocketService {
	return &WebSocketService{
		clients:     make(map[uint64][]*WebSocketClient),
		chatService: chatService,
	}
}

// HandleConnection 处理新的WebSocket连接
func (s *WebSocketService) HandleConnection(conn *websocket.Conn, userID uint64, clientID string) {
	// 创建新的客户端
	client := &WebSocketClient{
		Conn:      conn,
		UserID:    userID,
		ClientID:  clientID,
		SendChan:  make(chan []byte, 256),
		closeChan: make(chan struct{}),
	}

	// 注册客户端
	s.registerClient(client)

	// 启动读写协程
	go s.readPump(client)
	go s.writePump(client)
}

// registerClient 注册客户端连接
func (s *WebSocketService) registerClient(client *WebSocketClient) {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()

	// 将客户端添加到用户的连接列表中
	s.clients[client.UserID] = append(s.clients[client.UserID], client)
}

// unregisterClient 注销客户端连接
func (s *WebSocketService) unregisterClient(client *WebSocketClient) {
	s.clientsMutex.Lock()
	defer s.clientsMutex.Unlock()

	// 从用户的连接列表中移除此客户端
	if clients, ok := s.clients[client.UserID]; ok {
		for i, c := range clients {
			if c == client {
				// 移除客户端
				s.clients[client.UserID] = append(clients[:i], clients[i+1:]...)
				break
			}
		}

		// 如果用户没有更多连接，则删除此用户的条目
		if len(s.clients[client.UserID]) == 0 {
			delete(s.clients, client.UserID)
		}
	}

	// 关闭连接
	close(client.SendChan)
}

// readPump 从WebSocket连接读取消息
func (s *WebSocketService) readPump(client *WebSocketClient) {
	defer func() {
		s.unregisterClient(client)
		client.Conn.Close()
		close(client.closeChan)
	}()

	// 设置读取限制和超时
	client.Conn.SetReadLimit(4096) // 4KB
	client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	client.Conn.SetPongHandler(func(string) error {
		client.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket read error: %v\n", err)
			}
			break
		}

		// 处理收到的消息
		s.handleIncomingMessage(client, message)
	}
}

// writePump 向WebSocket连接写入消息
func (s *WebSocketService) writePump(client *WebSocketClient) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-client.SendChan:
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				// 通道已关闭
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := client.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			if err := w.Close(); err != nil {
				return
			}
		case <-ticker.C:
			// 发送 ping 消息
			client.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := client.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-client.closeChan:
			// 连接已关闭
			return
		}
	}
}

// handleIncomingMessage 处理收到的WebSocket消息
func (s *WebSocketService) handleIncomingMessage(client *WebSocketClient, message []byte) {
	// 解析消息
	var msg WebSocketMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("解析消息失败: %v", err)
		s.sendErrorMessage(client, "INVALID_FORMAT", "消息格式无效", err.Error(), msg.ClientMsgID)
		return
	}

	// 设置消息来源
	msg.Source = fmt.Sprintf("%d", client.UserID)

	// 根据消息类型处理
	switch msg.Type {
	case MessageTypeSend:
		s.handleSendMessage(client, &msg)
	case MessageTypeRead:
		s.handleReadReceipt(client, &msg)
	case MessageTypeTyping:
		s.handleTypingStatus(client, &msg)
	default:
		s.sendErrorMessage(client, "UNSUPPORTED_TYPE", "不支持的消息类型", fmt.Sprintf("类型: %s", msg.Type), msg.ClientMsgID)
	}
}

// handleSendMessage 处理发送消息
func (s *WebSocketService) handleSendMessage(client *WebSocketClient, msg *WebSocketMessage) {
	// 解析消息载荷
	var payload MessageSendPayload
	if err := mapToStruct(msg.Payload, &payload); err != nil {
		s.sendErrorMessage(client, "INVALID_PAYLOAD", "无效的消息载荷", err.Error(), msg.ClientMsgID)
		return
	}

	// 验证必要字段
	if payload.ConversationID == 0 {
		s.sendErrorMessage(client, "MISSING_CONVERSATION", "缺少会话ID", "", msg.ClientMsgID)
		return
	}

	// 调用服务发送消息
	message, err := s.chatService.SendMessage(payload.ConversationID, client.UserID, payload.Type, payload.Content, msg.ClientMsgID)
	if err != nil {
		s.sendErrorMessage(client, "SEND_FAILED", "发送消息失败", err.Error(), msg.ClientMsgID)
		return
	}

	// 发送确认回执
	s.sendAckMessage(client, message.ID, payload.ConversationID, "accepted", msg.ClientMsgID)

	// 广播消息给会话其他成员
	s.broadcastNewMessage(message, client.UserID)
}

// handleReadReceipt 处理已读回执
func (s *WebSocketService) handleReadReceipt(client *WebSocketClient, msg *WebSocketMessage) {
	// 解析载荷
	var payload ReadPayload
	if err := mapToStruct(msg.Payload, &payload); err != nil {
		s.sendErrorMessage(client, "INVALID_PAYLOAD", "无效的已读回执", err.Error(), msg.ClientMsgID)
		return
	}

	// 验证必要字段
	if payload.ConversationID == 0 || payload.ServerMsgID == 0 {
		s.sendErrorMessage(client, "MISSING_FIELDS", "缺少必要字段", "", msg.ClientMsgID)
		return
	}

	// 标记消息已读
	err := s.chatService.MarkMessagesAsRead(payload.ConversationID, client.UserID, payload.ServerMsgID)
	if err != nil {
		s.sendErrorMessage(client, "READ_MARK_FAILED", "标记已读失败", err.Error(), msg.ClientMsgID)
		return
	}

	// 获取会话中的其他成员，并广播已读状态
	// 这里需要查询会话成员，然后向除了当前用户外的所有成员广播已读状态
	// 简化起见，这里省略实现
}

// handleTypingStatus 处理输入中状态
func (s *WebSocketService) handleTypingStatus(client *WebSocketClient, msg *WebSocketMessage) {
	// 解析载荷
	var payload TypingPayload
	if err := mapToStruct(msg.Payload, &payload); err != nil {
		s.sendErrorMessage(client, "INVALID_PAYLOAD", "无效的输入状态", err.Error(), msg.ClientMsgID)
		return
	}

	// 验证必要字段
	if payload.ConversationID == 0 {
		s.sendErrorMessage(client, "MISSING_CONVERSATION", "缺少会话ID", "", msg.ClientMsgID)
		return
	}

	// 构建输入状态消息
	typingMsg := WebSocketMessage{
		Type:      MessageTypeTyping,
		Timestamp: time.Now().UnixNano() / 1e6, // 毫秒
		Version:   "1.0",
		Source:    fmt.Sprintf("%d", client.UserID),
		Payload: TypingPayload{
			ConversationID: payload.ConversationID,
			UserID:         fmt.Sprintf("%d", client.UserID),
			Typing:         payload.Typing,
		},
	}

	// 序列化并广播
	typingData, err := json.Marshal(typingMsg)
	if err != nil {
		log.Printf("序列化输入状态消息失败: %v", err)
		return
	}

	// 广播给会话的其他成员
	s.BroadcastToConversationMembers(payload.ConversationID, typingData, client.UserID)
}

// sendErrorMessage 发送错误消息
func (s *WebSocketService) sendErrorMessage(client *WebSocketClient, code string, message string, detail string, clientMsgID string) {
	errorMsg := WebSocketMessage{
		Type:        MessageTypeError,
		ClientMsgID: clientMsgID,
		Timestamp:   time.Now().UnixNano() / 1e6, // 毫秒
		Version:     "1.0",
		RequestID:   generateRequestID(),
		Payload: ErrorPayload{
			Code:    code,
			Message: message,
			Detail:  detail,
		},
	}

	// 序列化并发送
	data, err := json.Marshal(errorMsg)
	if err != nil {
		log.Printf("序列化错误消息失败: %v", err)
		return
	}

	select {
	case client.SendChan <- data:
		// 消息已入队
	default:
		// 通道已满，关闭连接
		s.unregisterClient(client)
		client.Conn.Close()
	}
}

// sendAckMessage 发送确认回执
func (s *WebSocketService) sendAckMessage(client *WebSocketClient, messageID uint64, conversationID uint64, status string, clientMsgID string) {
	ackMsg := WebSocketMessage{
		Type:        MessageTypeAck,
		ClientMsgID: clientMsgID,
		Timestamp:   time.Now().UnixNano() / 1e6, // 毫秒
		Version:     "1.0",
		Payload: MessageAckPayload{
			ConversationID: conversationID,
			ServerMsgID:    messageID,
			Status:         status,
			ServerTS:       time.Now().UnixNano() / 1e6,
		},
	}

	// 序列化并发送
	data, err := json.Marshal(ackMsg)
	if err != nil {
		log.Printf("序列化确认消息失败: %v", err)
		return
	}

	select {
	case client.SendChan <- data:
		// 消息已入队
	default:
		// 通道已满，关闭连接
		log.Printf("客户端消息队列已满，关闭连接: UserID=%d", client.UserID)
		s.unregisterClient(client)
		client.Conn.Close()
	}
}

// broadcastNewMessage 广播新消息给会话成员
func (s *WebSocketService) broadcastNewMessage(message *model.Message, senderID uint64) {
	// 获取发送者的详细信息
	var senderInfo model.User
	if err := s.chatService.db.Where("id = ?", message.SenderID).First(&senderInfo).Error; err != nil {
		log.Printf("获取发送者信息失败: %v", err)
		// 如果获取发送者信息失败，仍然广播消息，但不包含发送者详细信息
		senderInfo = model.User{
			ID:        message.SenderID,
			NickName:  fmt.Sprintf("用户%d", message.SenderID),
			AvatarURL: "",
		}
	}

	// 获取会话参与者列表，为每个参与者创建个性化的消息
	participants, err := s.getConversationParticipants(message.ConversationID)
	if err != nil {
		log.Printf("获取会话参与者失败: %v", err)
		return
	}

	// 向每个参与者发送个性化消息
	for _, participantID := range participants {
		if participantID != senderID {
			// 为每个接收者创建个性化的消息（包含is_my_message字段）
			broadcastMsg := WebSocketMessage{
				Type:      MessageTypeReceive,
				Timestamp: time.Now().UnixNano() / 1e6,
				Version:   "1.0",
				Source:    fmt.Sprintf("%d", senderID),
				Payload: map[string]interface{}{
					"id":              message.ID,
					"conversation_id": message.ConversationID,
					"sender_id":       message.SenderID,
					"type":            message.Type,
					"content":         message.Content,
					"created_at":      message.CreatedAt,
					"is_my_message":   message.SenderID == participantID, // 对于接收者来说，这总是false
					"sender": map[string]interface{}{
						"id":       senderInfo.ID,
						"nickname": senderInfo.NickName,
						"avatar":   senderInfo.AvatarURL,
					},
				},
			}

			// 序列化
			msgData, err := json.Marshal(broadcastMsg)
			if err != nil {
				log.Printf("序列化广播消息失败: %v", err)
				continue
			}

			// 发送给特定用户
			s.BroadcastToUser(participantID, msgData)
		}
	}
}

// BroadcastToUser 向指定用户的所有连接广播消息
func (s *WebSocketService) BroadcastToUser(userID uint64, message []byte) {
	s.clientsMutex.RLock()
	defer s.clientsMutex.RUnlock()

	if clients, ok := s.clients[userID]; ok {
		for i, client := range clients {
			select {
			case client.SendChan <- message:
				// 消息已发送
			default:
				// 通道已满，可能需要关闭此连接
				log.Printf("用户 %d 的连接 %d 消息队列已满，关闭连接\n", userID, i)
				s.unregisterClient(client)
				client.Conn.Close()
			}
		}
	}
}

// BroadcastToConversationMembers 向会话的所有成员广播消息
func (s *WebSocketService) BroadcastToConversationMembers(conversationID uint64, message []byte, excludeUserID uint64) {
	// 查询会话参与者
	participants, err := s.getConversationParticipants(conversationID)
	if err != nil {
		log.Printf("获取会话参与者失败: %v", err)
		return
	}

	// 向每个参与者发送消息（除了排除的用户）
	for _, participantID := range participants {
		if participantID != excludeUserID {
			s.BroadcastToUser(participantID, message)
		}
	}
}

// getConversationParticipants 获取会话的所有参与者ID
func (s *WebSocketService) getConversationParticipants(conversationID uint64) ([]uint64, error) {
	// 查询数据库获取会话的参与者
	var participants []uint64

	// 查询数据库
	rows, err := s.chatService.db.Raw("SELECT user_id FROM participants WHERE conversation_id = ?", conversationID).Rows()
	if err != nil {
		log.Printf("查询参与者失败: %v\n", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var userID uint64
		if err := rows.Scan(&userID); err != nil {
			log.Printf("扫描参与者ID失败: %v\n", err)
			return nil, err
		}
		participants = append(participants, userID)
	}

	return participants, nil
}

// 辅助函数

// mapToStruct 将map[string]interface{}转换为结构体
func mapToStruct(input interface{}, output interface{}) error {
	// 先转换为JSON
	jsonData, err := json.Marshal(input)
	if err != nil {
		return err
	}

	// 再解析回结构体
	return json.Unmarshal(jsonData, output)
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	return fmt.Sprintf("req-%d-%s", time.Now().Unix(), randomString(6))
}

// BroadcastConversationCreation 广播会话创建通知给所有参与者
func (s *WebSocketService) BroadcastConversationCreation(conversation *model.Conversation, participantIDs []uint64, conversationData map[string]interface{}) {
	// 为每个参与者发送个性化的会话数据
	for _, participantID := range participantIDs {
		// 为每个参与者构建个性化的会话数据
		personalizedData := s.chatService.buildConversationDataForBroadcast(conversation, participantID)

		// 构建会话创建通知消息
		creationMsg := WebSocketMessage{
			Type:      MessageTypeConversationNew,
			Timestamp: time.Now().UnixNano() / 1e6,
			Version:   "1.0",
			Payload: ConversationNewPayload{
				ConversationID:   conversation.ID,
				Type:             conversation.Type,
				Title:            conversation.Title,
				OwnerID:          conversation.OwnerID,
				Participants:     participantIDs,
				CreatedAt:        conversation.CreatedTime.Format(time.RFC3339),
				ConversationData: personalizedData,
			},
		}

		// 序列化消息
		msgData, err := json.Marshal(creationMsg)
		if err != nil {
			log.Printf("序列化会话创建通知失败: %v", err)
			continue
		}

		// 向指定参与者发送通知
		s.BroadcastToUser(participantID, msgData)
	}
}

// BroadcastConversationUpdate 广播会话更新通知
func (s *WebSocketService) BroadcastConversationUpdate(conversationID uint64, updateType string, updateData map[string]interface{}, excludeUserID uint64) {
	// 构建会话更新通知消息
	updateMsg := WebSocketMessage{
		Type:      MessageTypeConversationUpdate,
		Timestamp: time.Now().UnixNano() / 1e6,
		Version:   "1.0",
		Payload: ConversationUpdatePayload{
			ConversationID: conversationID,
			UpdateType:     updateType,
			UpdateData:     updateData,
			UpdatedAt:      time.Now().Format(time.RFC3339),
		},
	}

	// 序列化消息
	msgData, err := json.Marshal(updateMsg)
	if err != nil {
		log.Printf("序列化会话更新通知失败: %v", err)
		return
	}

	// 广播给会话的所有成员（排除指定用户）
	s.BroadcastToConversationMembers(conversationID, msgData, excludeUserID)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[time.Now().UnixNano()%int64(len(chars))]
		time.Sleep(1 * time.Nanosecond) // 确保随机性
	}
	return string(result)
}

// BroadcastFriendRequest 广播好友请求通知
func (s *WebSocketService) BroadcastFriendRequest(requestID uint64, fromUser, toUser map[string]interface{}, message, requestType string) {
	// 构建好友请求通知消息
	friendRequestMsg := WebSocketMessage{
		Type:      MessageTypeFriendRequest,
		Timestamp: time.Now().UnixNano() / 1e6,
		Version:   "1.0",
		Payload: FriendRequestPayload{
			RequestID:   requestID,
			FromUser:    fromUser,
			ToUser:      toUser,
			Message:     message,
			Status:      "pending",
			CreatedAt:   time.Now().Format(time.RFC3339),
			RequestType: requestType, // "new", "accept", "reject"
		},
	}

	// 序列化消息
	msgData, err := json.Marshal(friendRequestMsg)
	if err != nil {
		log.Printf("序列化好友请求通知失败: %v", err)
		return
	}

	// 根据请求类型决定发送对象
	switch requestType {
	case "new":
		// 新的好友请求，发送给接收方
		if toUserID, ok := toUser["id"].(uint64); ok {
			s.BroadcastToUser(toUserID, msgData)
		}
	case "accept", "reject":
		// 好友请求被处理，发送给发送方
		if fromUserID, ok := fromUser["id"].(uint64); ok {
			s.BroadcastToUser(fromUserID, msgData)
		}
	}
}

// BroadcastFriendRequestResult 广播好友请求处理结果
func (s *WebSocketService) BroadcastFriendRequestResult(requestID uint64, result string, user map[string]interface{}, targetUserID uint64) {
	// 构建好友请求结果通知消息
	resultMsg := WebSocketMessage{
		Type:      MessageTypeFriendRequestResult,
		Timestamp: time.Now().UnixNano() / 1e6,
		Version:   "1.0",
		Payload: FriendRequestResultPayload{
			RequestID: requestID,
			Result:    result, // "accepted" 或 "rejected"
			User:      user,
			Timestamp: time.Now().Format(time.RFC3339),
		},
	}

	// 序列化消息
	msgData, err := json.Marshal(resultMsg)
	if err != nil {
		log.Printf("序列化好友请求结果通知失败: %v", err)
		return
	}

	// 发送给目标用户（通常是发送请求的用户）
	s.BroadcastToUser(targetUserID, msgData)
}
