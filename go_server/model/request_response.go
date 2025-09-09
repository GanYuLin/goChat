package model

// SendCodeRequest 发送验证码请求
type SendCodeRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required"`
	Type        string `json:"type" binding:"required,oneof=login register"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required_without=Nickname"`
	Code        string `json:"code" binding:"required_with=PhoneNumber"`
	Nickname    string `json:"nickname" binding:"required_without=PhoneNumber"`
	Password    string `json:"password" binding:"required_with=Nickname"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	PhoneNumber string `json:"phone_number" binding:"required_without=Email"`
	Code        string `json:"code" binding:"required_with=PhoneNumber"`
	Email       string `json:"email" binding:"required_without=PhoneNumber,omitempty,email"`
	Nickname    string `json:"nickname" binding:"required"`
	Password    string `json:"password" binding:"required"`
	Avatar      string `json:"avatar"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	Token string    `json:"token"`
	User  UserBrief `json:"user"`
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Username  string `json:"username"`
	AvatarURL string `json:"avatar_url"`
	Bio       string `json:"bio"`
	Email     string `json:"email"`
}

// UserBrief 用户简要信息
type UserBrief struct {
	ID            uint64 `json:"id"`
	Username      string `json:"username"`
	AvatarURL     string `json:"avatar_url"`
	IsExpert      bool   `json:"is_expert"`
	FollowCount   int    `json:"follow_count"`
	FollowerCount int    `json:"follower_count"`
	PostCount     int    `json:"post_count"`
}

// UserInfo 用户信息
type UserInfo struct {
	ID        uint64 `json:"user_id"`
	Username  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

// 以下为聊天相关模型

// CreateConversationRequest 创建会话请求
type CreateConversationRequest struct {
	Type           string   `json:"type" binding:"required,oneof=single group"` // 会话类型：single或group
	Title          string   `json:"title"`                                      // 群聊标题，单聊可为空
	ParticipantIDs []uint64 `json:"participant_ids" binding:"required"`         // 参与者ID列表
}

// ConversationResponse 会话响应
type ConversationResponse struct {
	ID        uint64 `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	OwnerID   uint64 `json:"owner_id"`
	CreatedAt string `json:"created_at"`
}

// ConversationsResponse 会话列表响应
type ConversationsResponse struct {
	Conversations []ConversationWithLastMessage `json:"conversations"`
}

// ConversationWithLastMessage 带最后一条消息的会话
type ConversationWithLastMessage struct {
	ID           uint64        `json:"id"`
	Type         string        `json:"type"`
	Title        string        `json:"title"`
	LastMessage  *MessageBrief `json:"last_message,omitempty"`
	UnreadCount  int           `json:"unread_count"`
	Muted        bool          `json:"muted"`
	UpdatedAt    string        `json:"updated_at"`
	Participants []UserBrief   `json:"participants,omitempty"`
}

// MessageBrief 消息简要信息
type MessageBrief struct {
	ID        uint64 `json:"id"`
	Type      string `json:"type"`
	Content   string `json:"content"`
	SenderID  uint64 `json:"sender_id"`
	CreatedAt string `json:"created_at"`
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	Type        string      `json:"type" binding:"required,oneof=text image file"` // 消息类型
	Content     string      `json:"content" binding:"required"`                    // 消息内容
	ClientMsgID string      `json:"client_msg_id"`                                 // 客户端消息ID(可选)
	Extra       interface{} `json:"extra"`                                         // 额外信息(可选)
}

// MessageResponse 消息响应
type MessageResponse struct {
	ID             uint64 `json:"id"`
	ConversationID uint64 `json:"conversation_id"`
	SenderID       uint64 `json:"sender_id"`
	Type           string `json:"type"`
	Content        string `json:"content"`
	ClientMsgID    string `json:"client_msg_id,omitempty"`
	CreatedAt      string `json:"created_at"`
}

// MessagesResponse 消息列表响应
type MessagesResponse struct {
	Messages   []MessageResponse `json:"messages"`
	NextCursor *uint64           `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// MarkReadRequest 标记已读请求
type MarkReadRequest struct {
	MessageID uint64 `json:"message_id" binding:"required"` // 消息ID
}

// SendFriendRequest 发送好友请求
type SendFriendRequest struct {
	ToUserID uint64 `json:"to_user_id" binding:"required"` // 对方用户ID
	Message  string `json:"message"`                       // 附加消息
}

// FriendRequestResponse 好友请求响应
type FriendRequestResponse struct {
	ID        uint64    `json:"id"`
	FromUser  UserBrief `json:"from_user"`
	ToUser    UserBrief `json:"to_user"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt string    `json:"created_at"`
}

// FriendResponse 好友信息
type FriendResponse struct {
	UserID    uint64 `json:"user_id"`
	FriendID  uint64 `json:"friend_id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
	Remark    string `json:"remark"`
	Since     string `json:"since"`
}
