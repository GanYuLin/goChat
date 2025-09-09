package model

// 搜索响应结构
type SearchResponse struct {
	Users    []SearchUserResponse    `json:"users,omitempty"`
	Posts    []SearchPostResponse    `json:"posts,omitempty"`
	Topics   []SearchTopicResponse   `json:"topics,omitempty"`
	Chats    []SearchChatResponse    `json:"chats,omitempty"`
	Messages []SearchMessageResponse `json:"messages,omitempty"`
}

// 用户搜索结果
type SearchUserResponse struct {
	ID            uint64 `json:"id"`
	UserID        string `json:"user_id"`
	Nickname      string `json:"nickname"`
	AvatarURL     string `json:"avatar_url"`
	FollowerCount int    `json:"follower_count"`
	Bio           string `json:"bio,omitempty"`
	IsFollowing   bool   `json:"is_following"`
}

// 动态搜索结果
type SearchPostResponse struct {
	ID           uint64                 `json:"id"`
	ContentText  string                 `json:"content_text"`
	LikeCount    int                    `json:"like_count"`
	CommentCount int                    `json:"comment_count"`
	CreatedAt    int64                  `json:"created_at"`
	User         SearchPostUserResponse `json:"user"`
}

// 动态用户信息
type SearchPostUserResponse struct {
	ID        uint64 `json:"id"`
	UserID    string `json:"user_id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

// 话题搜索结果
type SearchTopicResponse struct {
	ID        uint64 `json:"id"`
	Name      string `json:"name"`
	PostCount int    `json:"post_count"`
}

// 会话搜索结果
type SearchChatResponse struct {
	ID           uint64                `json:"id"`
	Type         string                `json:"type"` // single或group
	Title        string                `json:"title,omitempty"`
	LastMessage  *SearchMessagePreview `json:"last_message,omitempty"`
	Participants []SearchUserBrief     `json:"participants"`
	UpdatedAt    int64                 `json:"updated_at"`
}

// 用户简要信息
type SearchUserBrief struct {
	UserID    string `json:"user_id"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}

// 消息预览
type SearchMessagePreview struct {
	Content   string `json:"content"`
	Type      string `json:"type"`
	SenderID  uint64 `json:"sender_id"`
	CreatedAt int64  `json:"created_at"`
}

// 消息搜索结果
type SearchMessageResponse struct {
	ID               uint64          `json:"id"`
	ConversationID   uint64          `json:"conversation_id"`
	SenderID         uint64          `json:"sender_id"`
	SenderName       string          `json:"sender_name"`
	SenderAvatar     string          `json:"sender_avatar"`
	Type             string          `json:"type"`
	Content          string          `json:"content"`
	CreatedAt        int64           `json:"created_at"`
	ConversationInfo SearchChatBrief `json:"conversation_info"`
}

// 会话简要信息
type SearchChatBrief struct {
	ID    uint64 `json:"id"`
	Type  string `json:"type"`
	Title string `json:"title,omitempty"`
}
