package service

import (
	"errors"
	"time"

	"go_server/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ChatService 聊天服务
type ChatService struct {
	db        *gorm.DB
	wsService *WebSocketService
}

// NewChatService 创建聊天服务
func NewChatService(db *gorm.DB) *ChatService {
	return &ChatService{
		db: db,
	}
}

// SetWebSocketService 设置WebSocket服务（用于解决循环依赖）
func (s *ChatService) SetWebSocketService(wsService *WebSocketService) {
	s.wsService = wsService
}

// CreateConversation 创建会话
func (s *ChatService) CreateConversation(creatorID uint64, participantIDs []uint64, conversationType string, title string) (*model.Conversation, error) {
	// 检查参与者是否存在
	var count int64
	if err := s.db.Model(&model.User{}).Where("id IN ?", participantIDs).Count(&count).Error; err != nil {
		return nil, err
	}
	if int(count) != len(participantIDs) {
		return nil, errors.New("部分用户不存在")
	}

	// 检查单聊是否已存在
	if conversationType == "single" && len(participantIDs) == 2 {
		var participantCount int64

		// 查找是否存在相同参与者的单聊会话
		if err := s.db.Model(&model.Participant{}).
			Select("conversation_id").
			Where("user_id IN ? AND conversation_id IN (SELECT id FROM Conversations WHERE type = 'single')",
				append(participantIDs, creatorID)).
			Group("conversation_id").
			Having("COUNT(DISTINCT user_id) = ?", len(participantIDs)+1).
			Count(&participantCount).Error; err != nil {
			return nil, err
		}

		if participantCount > 0 {
			return nil, errors.New("会话已存在")
		}
	}

	// 开启事务
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// 创建会话
	conversation := model.Conversation{
		Type:    conversationType,
		Title:   title,
		OwnerID: creatorID,
	}

	if err := tx.Create(&conversation).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 添加创建者作为参与者
	creatorParticipant := model.Participant{
		ConversationID: conversation.ID,
		UserID:         creatorID,
		Role:           1, // 1 表示管理员/创建者
	}

	if err := tx.Create(&creatorParticipant).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 添加其他参与者
	for _, participantID := range participantIDs {
		if participantID == creatorID {
			continue // 跳过创建者
		}

		participant := model.Participant{
			ConversationID: conversation.ID,
			UserID:         participantID,
			Role:           0, // 0 表示普通成员
		}

		if err := tx.Create(&participant).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	// 准备所有参与者ID列表（包括创建者）
	allParticipantIDs := append(participantIDs, creatorID)

	// 发送会话创建通知（如果WebSocket服务可用）
	if s.wsService != nil {
		// 广播给所有参与者
		s.wsService.BroadcastConversationCreation(&conversation, allParticipantIDs, nil)
	}

	return &conversation, nil
}

// GetConversations 获取用户的会话列表
func (s *ChatService) GetConversations(userID uint64, limit int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	// 使用一个查询获取所有会话，然后在应用层去重
	rows, err := s.db.Raw(`
		SELECT 
			c.id, c.type, c.title, c.owner_id, c.last_message_id, c.created_time, c.updated_time,
			m.id as last_message_id, m.sender_id as last_sender_id, m.type as last_message_type, 
			m.content as last_message_content, m.created_at as last_message_time,
			(SELECT COUNT(*) FROM Messages WHERE conversation_id = c.id AND id > IFNULL(
				(SELECT last_read_message_id FROM Participants WHERE conversation_id = c.id AND user_id = ?), 0
			)) as unread_count,
			other_user.id as other_user_id,
			other_user.nickname as other_user_nickname,
			other_user.avatar_url as other_user_avatar
		FROM Conversations c
		LEFT JOIN Messages m ON c.last_message_id = m.id
		JOIN Participants p1 ON c.id = p1.conversation_id AND p1.user_id = ?
		LEFT JOIN Participants p2 ON c.id = p2.conversation_id AND p2.user_id != ? AND c.type = 'single'
		LEFT JOIN Users other_user ON p2.user_id = other_user.id
		ORDER BY c.updated_time DESC
	`, userID, userID, userID).Rows()

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// 用于去重的map，key为对方用户ID
	seenUsers := make(map[uint64]bool)

	for rows.Next() {
		var conversation struct {
			ID                 uint64
			Type               string
			Title              string
			OwnerID            uint64
			LastMessageID      *uint64
			CreatedTime        time.Time
			UpdatedTime        time.Time
			LastSenderID       *uint64
			LastMessageType    *string
			LastMessageContent *string
			LastMessageTime    *time.Time
			UnreadCount        int
			OtherUserID        *uint64
			OtherUserNickname  *string
			OtherUserAvatar    *string
		}

		if err := s.db.ScanRows(rows, &conversation); err != nil {
			return nil, err
		}

		// 对于单聊，检查是否已经有该用户的会话
		if conversation.Type == "single" && conversation.OtherUserID != nil {
			if seenUsers[*conversation.OtherUserID] {
				continue // 跳过重复的用户会话
			}
			seenUsers[*conversation.OtherUserID] = true
		}

		// 格式化返回结果
		result := map[string]interface{}{
			"id":           conversation.ID,
			"type":         conversation.Type,
			"owner_id":     conversation.OwnerID,
			"created_at":   conversation.CreatedTime,
			"updated_at":   conversation.UpdatedTime,
			"unread_count": conversation.UnreadCount,
		}

		// 设置会话标题和头像
		if conversation.Type == "single" && conversation.OtherUserNickname != nil {
			// 单聊：使用对方的昵称和头像
			result["title"] = *conversation.OtherUserNickname
			if conversation.OtherUserAvatar != nil && *conversation.OtherUserAvatar != "" {
				result["avatar"] = *conversation.OtherUserAvatar
			}
			result["other_user_id"] = conversation.OtherUserID
		} else {
			// 群聊：使用群聊标题
			result["title"] = conversation.Title
			if conversation.Title == "" {
				result["title"] = "群聊" // 默认群聊名称
			}
			result["avatar"] = nil // 群聊头像可以后续实现
		}

		// 如果有最后一条消息，添加到结果中
		if conversation.LastMessageID != nil {
			result["last_message"] = map[string]interface{}{
				"id":         *conversation.LastMessageID,
				"sender_id":  *conversation.LastSenderID,
				"type":       *conversation.LastMessageType,
				"content":    *conversation.LastMessageContent,
				"created_at": *conversation.LastMessageTime,
			}
		}

		results = append(results, result)

		// 达到限制数量就停止
		if len(results) >= limit {
			break
		}
	}

	return results, nil
}

// GetMessages 获取会话的消息历史
func (s *ChatService) GetMessages(conversationID uint64, userID uint64, limit int, cursor *uint64) ([]model.Message, *uint64, error) {
	// 验证用户是否在会话中
	var participant model.Participant
	if err := s.db.Where("conversation_id = ? AND user_id = ?", conversationID, userID).First(&participant).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("用户不在此会话中")
		}
		return nil, nil, err
	}

	// 查询消息
	var messages []model.Message
	query := s.db.Where("conversation_id = ?", conversationID)

	// 如果提供了游标，则只获取 ID 小于游标的消息（向前获取历史消息）
	if cursor != nil && *cursor > 0 {
		query = query.Where("id < ?", *cursor)
	}

	if err := query.Order("id DESC").Limit(limit).Find(&messages).Error; err != nil {
		return nil, nil, err
	}

	// 如果没有消息，直接返回
	if len(messages) == 0 {
		return messages, nil, nil
	}

	// 计算下一个游标
	nextCursor := messages[len(messages)-1].ID

	// 更新用户的最后读取消息ID
	if len(messages) > 0 && (cursor == nil || *cursor == 0) {
		latestMessageID := messages[0].ID
		if err := s.db.Model(&model.Participant{}).
			Where("conversation_id = ? AND user_id = ?", conversationID, userID).
			Update("last_read_message_id", latestMessageID).Error; err != nil {
			// 更新失败只记录日志，不影响返回结果
			// logger.Error("更新用户最后读取消息ID失败", err)
		}
	}

	return messages, &nextCursor, nil
}

// SendMessage 发送消息
func (s *ChatService) SendMessage(conversationID uint64, senderID uint64, messageType string, content string, clientMsgID string) (*model.Message, error) {
	// 验证发送者是否在会话中
	var participant model.Participant
	if err := s.db.Where("conversation_id = ? AND user_id = ?", conversationID, senderID).First(&participant).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("用户不在此会话中")
		}
		return nil, err
	}

	// 如果提供了客户端消息ID，检查是否已经存在相同ID的消息（幂等处理）
	if clientMsgID != "" {
		var existingMessage model.Message
		err := s.db.Where("conversation_id = ? AND JSON_EXTRACT(extra, '$.client_msg_id') = ?", conversationID, clientMsgID).First(&existingMessage).Error
		if err == nil {
			// 消息已存在，直接返回
			return &existingMessage, nil
		}
	}

	// 准备JSON格式的extra字段
	var extraJSON string
	if clientMsgID != "" {
		extraJSON = `{"client_msg_id":"` + clientMsgID + `"}`
	} else {
		extraJSON = "{}"
	}

	// 创建消息
	message := model.Message{
		ConversationID: conversationID,
		SenderID:       senderID,
		Type:           messageType,
		Content:        content,
		Extra:          extraJSON, // JSON格式存储额外信息
	}

	// 开启事务
	tx := s.db.Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}

	// 保存消息
	if err := tx.Create(&message).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 更新会话的最后消息ID和更新时间
	if err := tx.Model(&model.Conversation{}).
		Where("id = ?", conversationID).
		Updates(map[string]interface{}{
			"last_message_id": message.ID,
			"updated_time":    time.Now(),
		}).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return &message, nil
}

// GetMessagesWithSenderInfo 获取消息对应的发送者信息
func (s *ChatService) GetMessagesWithSenderInfo(messages []model.Message) (map[uint64]model.User, error) {
	// 收集所有不同的发送者ID
	senderIDs := make(map[uint64]bool)
	for _, msg := range messages {
		senderIDs[msg.SenderID] = true
	}

	// 将map的key转换为slice
	var ids []uint64
	for id := range senderIDs {
		ids = append(ids, id)
	}

	// 如果没有消息，返回空map
	if len(ids) == 0 {
		return make(map[uint64]model.User), nil
	}

	// 批量查询用户信息
	var users []model.User
	if err := s.db.Where("id IN ?", ids).Find(&users).Error; err != nil {
		return nil, err
	}

	// 构建用户信息映射
	userInfoMap := make(map[uint64]model.User)
	for _, user := range users {
		userInfoMap[user.ID] = user
	}

	return userInfoMap, nil
}

// MarkMessagesAsRead 标记消息为已读
func (s *ChatService) MarkMessagesAsRead(conversationID uint64, userID uint64, messageID uint64) error {
	// 验证用户是否在会话中
	var participant model.Participant
	if err := s.db.Where("conversation_id = ? AND user_id = ?", conversationID, userID).First(&participant).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("用户不在此会话中")
		}
		return err
	}

	// 验证消息是否存在
	var message model.Message
	if err := s.db.Where("id = ? AND conversation_id = ?", messageID, conversationID).First(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("消息不存在")
		}
		return err
	}

	// 更新用户的最后读取消息ID
	if err := s.db.Model(&model.Participant{}).
		Where("conversation_id = ? AND user_id = ?", conversationID, userID).
		Update("last_read_message_id", messageID).Error; err != nil {
		return err
	}

	// 创建或更新消息回执
	receipt := model.MessageReceipt{
		MessageID: messageID,
		UserID:    userID,
	}

	// 记录已读时间
	now := time.Now()
	receipt.ReadAt = &now

	return s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "message_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"read_at"}),
	}).Create(&receipt).Error
}

// GetExistingConversation 检查与指定用户的单聊会话是否已存在
func (s *ChatService) GetExistingConversation(userID1, userID2 uint64) (*model.Conversation, error) {
	var conversation model.Conversation

	// 查找两个用户之间是否已存在单聊会话，返回最新的一个
	err := s.db.Raw(`
		SELECT DISTINCT c.* 
		FROM Conversations c
		JOIN Participants p1 ON c.id = p1.conversation_id AND p1.user_id = ?
		JOIN Participants p2 ON c.id = p2.conversation_id AND p2.user_id = ?
		WHERE c.type = 'single'
		ORDER BY c.updated_time DESC
		LIMIT 1
	`, userID1, userID2).First(&conversation).Error

	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // 没有找到会话，返回nil而不是错误
		}
		return nil, err
	}

	return &conversation, nil
}

// buildConversationDataForBroadcast 构建用于广播的完整会话数据
func (s *ChatService) buildConversationDataForBroadcast(conversation *model.Conversation, currentUserID uint64) map[string]interface{} {
	// 基础会话数据
	conversationData := map[string]interface{}{
		"id":           conversation.ID,
		"type":         conversation.Type,
		"owner_id":     conversation.OwnerID,
		"created_at":   conversation.CreatedTime,
		"updated_at":   conversation.UpdatedTime,
		"unread_count": 0, // 新会话未读数为0
	}

	// 设置标题和头像
	if conversation.Type == "single" {
		// 单聊：查找对方用户信息
		var otherUser model.User
		err := s.db.Raw(`
			SELECT u.* FROM Users u
			JOIN Participants p ON u.id = p.user_id
			WHERE p.conversation_id = ? AND p.user_id != ?
			LIMIT 1
		`, conversation.ID, currentUserID).First(&otherUser).Error

		if err == nil {
			conversationData["title"] = otherUser.NickName
			conversationData["avatar"] = otherUser.AvatarURL
			conversationData["other_user_id"] = otherUser.ID
		} else {
			conversationData["title"] = "未知用户"
			conversationData["avatar"] = nil
		}
	} else {
		// 群聊：使用群聊标题
		if conversation.Title != "" {
			conversationData["title"] = conversation.Title
		} else {
			conversationData["title"] = "群聊"
		}
		conversationData["avatar"] = nil // 群聊头像可以后续实现
	}

	return conversationData
}
