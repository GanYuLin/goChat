package controller

import (
	"net/http"
	"strconv"

	"go_server/service"

	"github.com/gin-gonic/gin"
)

// ChatController 处理聊天相关的请求
type ChatController struct {
	chatService *service.ChatService
}

// NewChatController 创建聊天控制器
func NewChatController(chatService *service.ChatService) *ChatController {
	return &ChatController{
		chatService: chatService,
	}
}

// CreateConversation 创建会话
// @Summary 创建会话
// @Description 创建新会话(单聊/群聊)
// @Tags 聊天
// @Accept json
// @Produce json
// @Param request body model.CreateConversationRequest true "创建会话信息"
// @Success 201 {object} model.ConversationResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /chat/conversations [post]
func (c *ChatController) CreateConversation(ctx *gin.Context) {
	var req struct {
		Type           string   `json:"type" binding:"required,oneof=single group"` // 会话类型：single或group
		Title          string   `json:"title"`                                      // 群聊标题，单聊可为空
		ParticipantIDs []uint64 `json:"participant_ids" binding:"required"`         // 参与者ID列表
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 从JWT获取当前用户ID
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	conversation, err := c.chatService.CreateConversation(currentUserID, req.ParticipantIDs, req.Type, req.Title)
	if err != nil {
		if err.Error() == "会话已存在" {
			ctx.JSON(http.StatusConflict, gin.H{
				"code":    409,
				"message": "会话已存在",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "创建会话失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"code":    0,
		"success": true,
		"data": gin.H{
			"conversation": gin.H{
				"id":         conversation.ID,
				"type":       conversation.Type,
				"title":      conversation.Title,
				"owner_id":   conversation.OwnerID,
				"created_at": conversation.CreatedTime,
			},
		},
	})
}

// GetConversations 获取会话列表
// @Summary 获取会话列表
// @Description 获取当前用户的会话列表
// @Tags 聊天
// @Accept json
// @Produce json
// @Param limit query int false "返回条数限制" default(50)
// @Success 200 {object} model.ConversationsResponse
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /chat/conversations [get]
func (c *ChatController) GetConversations(ctx *gin.Context) {
	// 从JWT获取当前用户ID
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	// 获取分页参数
	limit := 50
	if limitQuery := ctx.Query("limit"); limitQuery != "" {
		if parsedLimit, err := strconv.Atoi(limitQuery); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	conversations, err := c.chatService.GetConversations(currentUserID, limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取会话列表失败",
			"error":   err.Error(),
		})
		return
	}

	// 确保返回空数组而不是null
	if conversations == nil {
		conversations = []map[string]interface{}{}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"success": true,
		"data": gin.H{
			"conversations": conversations,
		},
	})
}

// GetMessages 获取会话消息
// @Summary 获取会话消息
// @Description 获取指定会话的消息历史，包含发送者信息
// @Tags 聊天
// @Accept json
// @Produce json
// @Param id path int true "会话ID"
// @Param limit query int false "返回条数限制" default(50)
// @Param cursor query int false "游标(消息ID)"
// @Success 200 {object} model.MessagesResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /chat/conversations/{id}/messages [get]
func (c *ChatController) GetMessages(ctx *gin.Context) {
	// 解析路径参数
	conversationIDStr := ctx.Param("id")
	conversationID, err := strconv.ParseUint(conversationIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的会话ID",
		})
		return
	}

	// 从JWT获取当前用户ID
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	// 获取分页参数
	limit := 50
	if limitQuery := ctx.Query("limit"); limitQuery != "" {
		if parsedLimit, err := strconv.Atoi(limitQuery); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	// 解析游标
	var cursor *uint64
	if cursorQuery := ctx.Query("cursor"); cursorQuery != "" {
		if parsedCursor, err := strconv.ParseUint(cursorQuery, 10, 64); err == nil {
			cursor = &parsedCursor
		}
	}

	// 获取消息
	messages, nextCursor, err := c.chatService.GetMessages(conversationID, currentUserID, limit, cursor)
	if err != nil {
		if err.Error() == "用户不在此会话中" {
			ctx.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "用户不在此会话中",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取消息失败",
			"error":   err.Error(),
		})
		return
	}

	// 获取所有相关用户信息
	userInfoMap, err := c.chatService.GetMessagesWithSenderInfo(messages)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "获取用户信息失败",
			"error":   err.Error(),
		})
		return
	}

	// 构建消息响应
	var messageList []map[string]interface{}
	// 确保messageList至少是空数组而不是nil
	if len(messages) == 0 {
		messageList = make([]map[string]interface{}, 0)
	}

	for _, msg := range messages {
		senderInfo := userInfoMap[msg.SenderID]

		messageData := map[string]interface{}{
			"id":              msg.ID,
			"conversation_id": msg.ConversationID,
			"sender_id":       msg.SenderID,
			"type":            msg.Type,
			"content":         msg.Content,
			"created_at":      msg.CreatedAt,
			"is_my_message":   msg.SenderID == currentUserID, // 标识是否为当前用户发送的消息
			"sender": map[string]interface{}{
				"id":       senderInfo.ID,
				"nickname": senderInfo.NickName,
				"avatar":   senderInfo.AvatarURL,
			},
		}

		messageList = append(messageList, messageData)
	}

	response := gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"messages": messageList,
		},
	}

	// 如果有下一页，添加游标
	if nextCursor != nil {
		response["data"].(gin.H)["next_cursor"] = *nextCursor
		response["data"].(gin.H)["has_more"] = len(messages) == limit
	} else {
		response["data"].(gin.H)["has_more"] = false
	}

	ctx.JSON(http.StatusOK, response)
}

// SendMessage 发送消息
// @Summary 发送消息
// @Description 向指定会话发送消息
// @Tags 聊天
// @Accept json
// @Produce json
// @Param id path int true "会话ID"
// @Param message body model.SendMessageRequest true "消息内容"
// @Success 200 {object} model.MessageResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /chat/conversations/{id}/messages [post]
func (c *ChatController) SendMessage(ctx *gin.Context) {
	// 解析路径参数
	conversationIDStr := ctx.Param("id")
	conversationID, err := strconv.ParseUint(conversationIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的会话ID",
		})
		return
	}

	var req struct {
		Type        string      `json:"type" binding:"required,oneof=text image file"` // 消息类型
		Content     string      `json:"content" binding:"required"`                    // 消息内容
		ClientMsgID string      `json:"client_msg_id"`                                 // 客户端消息ID(可选)
		Extra       interface{} `json:"extra"`                                         // 额外信息(可选)
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 从JWT获取当前用户ID
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	// 发送消息
	message, err := c.chatService.SendMessage(conversationID, currentUserID, req.Type, req.Content, req.ClientMsgID)
	if err != nil {
		if err.Error() == "用户不在此会话中" {
			ctx.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "用户不在此会话中",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "发送消息失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"message": gin.H{
				"id":              message.ID,
				"conversation_id": message.ConversationID,
				"sender_id":       message.SenderID,
				"type":            message.Type,
				"content":         message.Content,
				"client_msg_id":   req.ClientMsgID,
				"created_at":      message.CreatedAt,
			},
		},
	})
}

// MarkRead 标记消息已读
// @Summary 标记消息已读
// @Description 标记会话中的消息为已读
// @Tags 聊天
// @Accept json
// @Produce json
// @Param id path int true "会话ID"
// @Param request body model.MarkReadRequest true "标记请求"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 403 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /chat/conversations/{id}/read [post]
func (c *ChatController) MarkRead(ctx *gin.Context) {
	// 解析路径参数
	conversationIDStr := ctx.Param("id")
	conversationID, err := strconv.ParseUint(conversationIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的会话ID",
		})
		return
	}

	var req struct {
		MessageID uint64 `json:"message_id" binding:"required"` // 消息ID
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "参数错误",
			"error":   err.Error(),
		})
		return
	}

	// 从JWT获取当前用户ID
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	// 标记已读
	err = c.chatService.MarkMessagesAsRead(conversationID, currentUserID, req.MessageID)
	if err != nil {
		if err.Error() == "用户不在此会话中" {
			ctx.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "用户不在此会话中",
			})
			return
		}
		if err.Error() == "消息不存在" {
			ctx.JSON(http.StatusNotFound, gin.H{
				"code":    404,
				"message": "消息不存在",
			})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "标记消息已读失败",
			"error":   err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "marked",
	})
}

// GetExistingConversation 检查与指定用户的会话是否已存在
// @Summary 检查已存在的会话
// @Description 检查当前用户与指定用户之间是否已存在单聊会话
// @Tags 聊天
// @Accept json
// @Produce json
// @Param user_id path int true "目标用户ID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Security BearerAuth
// @Router /chat/conversations/check/{user_id} [get]
func (c *ChatController) GetExistingConversation(ctx *gin.Context) {
	// 获取当前用户ID
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    10005,
			"message": "用户未认证",
		})
		return
	}

	// 获取目标用户ID
	targetUserIDStr := ctx.Param("user_id")
	targetUserID, err := strconv.ParseUint(targetUserIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"code":    10001,
			"message": "无效的用户ID",
		})
		return
	}

	currentUserID := userID.(uint64)

	// 检查是否已存在会话
	conversation, err := c.chatService.GetExistingConversation(currentUserID, targetUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"code":    50001,
			"message": "服务器内部错误",
		})
		return
	}

	if conversation != nil {
		// 会话已存在，返回格式化的会话信息（与GetConversations接口保持一致）
		formattedConversation := map[string]interface{}{
			"id":         conversation.ID,
			"type":       conversation.Type,
			"title":      conversation.Title,
			"owner_id":   conversation.OwnerID,
			"created_at": conversation.CreatedTime,
			"updated_at": conversation.UpdatedTime,
		}

		ctx.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "会话已存在",
			"data": gin.H{
				"exists":       true,
				"conversation": formattedConversation,
			},
		})
	} else {
		// 会话不存在
		ctx.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gin.H{
				"exists": false,
			},
		})
	}
}
