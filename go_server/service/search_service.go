package service

import (
	"go_server/model"
	"strings"
	"time"

	"gorm.io/gorm"
)

type SearchService struct {
	db *gorm.DB
}

func NewSearchService(db *gorm.DB) *SearchService {
	return &SearchService{db: db}
}

// GlobalSearch 全局搜索
func (s *SearchService) GlobalSearch(query, searchType string, limit int, currentUserID uint64) (*model.SearchResponse, error) {
	response := &model.SearchResponse{}

	// 如果搜索关键词为空，返回空结果
	if strings.TrimSpace(query) == "" {
		return response, nil
	}

	// 根据搜索类型进行搜索
	if searchType == "all" || searchType == "users" {
		// 搜索用户
		var users []model.User
		if err := s.db.Where("nickname LIKE ? OR phone LIKE ?",
			"%"+query+"%", "%"+query+"%").
			Limit(limit).Find(&users).Error; err != nil {
			return nil, err
		}

		for _, user := range users {
			userResponse := model.SearchUserResponse{
				ID:            user.ID,
				UserID:        user.UserID, // 使用用户ID字段
				Nickname:      user.NickName,
				AvatarURL:     user.AvatarURL,
				FollowerCount: 0,  // 设置默认值
				Bio:           "", // 设置默认值
			}

			// 检查当前用户是否与该用户是好友
			if currentUserID > 0 {
				var friend model.Friend
				if err := s.db.Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)",
					currentUserID, user.ID, user.ID, currentUserID).
					First(&friend).Error; err == nil {
					userResponse.IsFollowing = true
				}
			}

			response.Users = append(response.Users, userResponse)
		}
	}

	// 添加聊天和消息搜索
	if searchType == "all" || searchType == "chats" {
		err := s.searchChats(query, limit, currentUserID, response)
		if err != nil {
			// 记录错误但不中断搜索
			// log.Printf("搜索会话失败: %v", err)
		}
	}

	if searchType == "all" || searchType == "messages" {
		err := s.searchMessages(query, limit, currentUserID, response)
		if err != nil {
			// 记录错误但不中断搜索
			// log.Printf("搜索消息失败: %v", err)
		}
	}

	return response, nil
}

// searchChats 搜索聊天会话
func (s *SearchService) searchChats(query string, limit int, userID uint64, response *model.SearchResponse) error {
	// 1. 搜索用户参与的、标题包含查询词的会话
	var conversations []struct {
		ID            uint64
		Type          string
		Title         string
		LastMessageID uint64
		UpdatedTime   time.Time
	}

	// 查找当前用户参与的、标题包含关键词的会话
	err := s.db.Raw(`
		SELECT c.id, c.type, c.title, c.last_message_id, c.updated_time
		FROM conversations c
		JOIN participants p ON c.id = p.conversation_id
		WHERE p.user_id = ?
		AND (c.title LIKE ? OR c.id IN (
			SELECT conversation_id 
			FROM participants 
			WHERE conversation_id IN (
				SELECT conversation_id 
				FROM participants 
				WHERE user_id = ?
			)
			AND user_id IN (
				SELECT id 
				FROM users 
				WHERE username LIKE ?
			)
		))
		ORDER BY c.updated_time DESC
		LIMIT ?
	`, userID, "%"+query+"%", userID, "%"+query+"%", limit).
		Scan(&conversations).Error

	if err != nil {
		return err
	}

	// 处理查询结果
	for _, conv := range conversations {
		// 获取参与者信息
		var participants []model.SearchUserBrief
		err := s.db.Raw(`
			SELECT u.id as user_id, u.username as nickname, u.avatar_url
			FROM users u
			JOIN participants p ON u.id = p.user_id
			WHERE p.conversation_id = ?
			LIMIT 10
		`, conv.ID).Scan(&participants).Error

		if err != nil {
			continue
		}

		// 获取最后一条消息
		var lastMessage *model.SearchMessagePreview
		if conv.LastMessageID > 0 {
			var msg struct {
				Content   string
				Type      string
				SenderID  uint64
				CreatedAt time.Time
			}

			if err := s.db.Raw(`
				SELECT content, type, sender_id, created_at
				FROM messages
				WHERE id = ?
			`, conv.LastMessageID).Scan(&msg).Error; err == nil {
				lastMessage = &model.SearchMessagePreview{
					Content:   msg.Content,
					Type:      msg.Type,
					SenderID:  msg.SenderID,
					CreatedAt: msg.CreatedAt.Unix(),
				}
			}
		}

		// 创建会话搜索结果
		chatResponse := model.SearchChatResponse{
			ID:           conv.ID,
			Type:         conv.Type,
			Title:        conv.Title,
			LastMessage:  lastMessage,
			Participants: participants,
			UpdatedAt:    conv.UpdatedTime.Unix(),
		}

		response.Chats = append(response.Chats, chatResponse)
	}

	return nil
}

// searchMessages 搜索消息
func (s *SearchService) searchMessages(query string, limit int, userID uint64, response *model.SearchResponse) error {
	// 搜索用户参与的会话中包含关键词的消息
	var messages []struct {
		ID             uint64
		ConversationID uint64
		SenderID       uint64
		Type           string
		Content        string
		CreatedAt      time.Time
		SenderName     string
		SenderAvatar   string
		ConvType       string
		ConvTitle      string
	}

	err := s.db.Raw(`
		SELECT m.id, m.conversation_id, m.sender_id, m.type, m.content, m.created_at, 
			   u.username as sender_name, u.avatar_url as sender_avatar,
			   c.type as conv_type, c.title as conv_title
		FROM messages m
		JOIN conversations c ON m.conversation_id = c.id
		JOIN participants p ON c.id = p.conversation_id
		JOIN users u ON m.sender_id = u.id
		WHERE p.user_id = ?
		AND m.content LIKE ?
		AND m.type = 'text'
		ORDER BY m.created_at DESC
		LIMIT ?
	`, userID, "%"+query+"%", limit).Scan(&messages).Error

	if err != nil {
		return err
	}

	// 处理查询结果
	for _, msg := range messages {
		messageResponse := model.SearchMessageResponse{
			ID:             msg.ID,
			ConversationID: msg.ConversationID,
			SenderID:       msg.SenderID,
			SenderName:     msg.SenderName,
			SenderAvatar:   msg.SenderAvatar,
			Type:           msg.Type,
			Content:        msg.Content,
			CreatedAt:      msg.CreatedAt.Unix(),
			ConversationInfo: model.SearchChatBrief{
				ID:    msg.ConversationID,
				Type:  msg.ConvType,
				Title: msg.ConvTitle,
			},
		}

		response.Messages = append(response.Messages, messageResponse)
	}

	return nil
}
