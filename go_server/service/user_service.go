package service

import (
	"fmt"
	"go_server/model"

	"gorm.io/gorm"
)

type UserService struct {
	db        *gorm.DB
	wsService *WebSocketService
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{
		db: db,
	}
}

// SetWebSocketService 设置WebSocket服务引用
func (s *UserService) SetWebSocketService(wsService *WebSocketService) {
	s.wsService = wsService
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(userID uint64) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (s *UserService) UpdateUser(userID uint64, req model.UpdateUserRequest) (*model.User, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, err
	}

	// 更新字段
	if req.Username != "" {
		user.NickName = req.Username
	}
	if req.AvatarURL != "" {
		user.AvatarURL = req.AvatarURL
	}

	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// GetUserDetail 获取用户详情（包含是否关注信息）
func (s *UserService) GetUserDetail(userID, currentUserID uint64) (*model.User, bool, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, false, err
	}

	// 检查当前用户是否关注了该用户
	var isFollowing bool
	if currentUserID > 0 {
		var follow model.Follow
		err := s.db.Where("follower_id = ? AND following_id = ?", currentUserID, userID).First(&follow).Error
		isFollowing = err == nil
	}

	return &user, isFollowing, nil
}

// Friends related methods
// CheckFriendship 检查是否是好友关系
func (s *UserService) CheckFriendship(userID1, userID2 uint64) (bool, error) {
	var count int64
	err := s.db.Model(&model.Friend{}).
		Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)",
			userID1, userID2, userID2, userID1).
		Count(&count).Error
	return count > 0, err
}

// CheckFriendRequest 检查是否已经发送过好友请求
func (s *UserService) CheckFriendRequest(fromUserID, toUserID uint64) (bool, error) {
	var count int64
	err := s.db.Model(&model.FriendRequest{}).
		Where("from_user_id = ? AND to_user_id = ? AND status = 'pending'", fromUserID, toUserID).
		Count(&count).Error
	return count > 0, err
}

// SendFriendRequest 发送好友请求
func (s *UserService) SendFriendRequest(fromUserID, toUserID uint64, message string) (uint64, error) {
	friendRequest := model.FriendRequest{
		FromUserID: fromUserID,
		ToUserID:   toUserID,
		Message:    message,
		Status:     "pending",
	}

	if err := s.db.Create(&friendRequest).Error; err != nil {
		return 0, err
	}

	// 发送WebSocket通知
	if s.wsService != nil {
		// 获取发送方用户信息
		var fromUser model.User
		if err := s.db.First(&fromUser, fromUserID).Error; err == nil {
			fromUserData := map[string]interface{}{
				"id":         fromUser.ID,
				"username":   fromUser.NickName,
				"avatar_url": fromUser.AvatarURL,
			}

			// 获取接收方用户信息
			var toUser model.User
			if err := s.db.First(&toUser, toUserID).Error; err == nil {
				toUserData := map[string]interface{}{
					"id":         toUser.ID,
					"username":   toUser.NickName,
					"avatar_url": toUser.AvatarURL,
				}

				// 广播好友请求通知给接收方
				s.wsService.BroadcastFriendRequest(friendRequest.ID, fromUserData, toUserData, message, "new")
			}
		}
	}

	return friendRequest.ID, nil
}

// GetFriendRequests 获取好友请求列表
func (s *UserService) GetFriendRequests(userID uint64) ([]model.FriendRequestResponse, error) {
	var requests []model.FriendRequest
	err := s.db.Where("(from_user_id = ? OR to_user_id = ?) AND status = 'pending'", userID, userID).
		Order("created_at DESC").
		Find(&requests).Error
	if err != nil {
		return nil, err
	}

	var responses []model.FriendRequestResponse
	for _, req := range requests {
		// 获取发送方用户信息
		var fromUser model.User
		s.db.First(&fromUser, req.FromUserID)

		// 获取接收方用户信息
		var toUser model.User
		s.db.First(&toUser, req.ToUserID)

		response := model.FriendRequestResponse{
			ID: req.ID,
			FromUser: model.UserBrief{
				ID:        fromUser.ID,
				Username:  fromUser.NickName,
				AvatarURL: fromUser.AvatarURL,
			},
			ToUser: model.UserBrief{
				ID:        toUser.ID,
				Username:  toUser.NickName,
				AvatarURL: toUser.AvatarURL,
			},
			Message:   req.Message,
			Status:    req.Status,
			CreatedAt: req.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		responses = append(responses, response)
	}

	return responses, nil
}

// AcceptFriendRequest 接受好友请求
func (s *UserService) AcceptFriendRequest(requestID, currentUserID uint64) error {
	var fromUserID uint64
	var fromUser, toUser model.User

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// 获取好友请求
		var request model.FriendRequest
		if err := tx.First(&request, requestID).Error; err != nil {
			return err
		}

		// 检查当前用户是否有权限接受此请求
		if request.ToUserID != currentUserID {
			return fmt.Errorf("无权操作此请求")
		}

		// 保存用户ID用于后续通知
		fromUserID = request.FromUserID

		// 更新请求状态为已接受
		if err := tx.Model(&model.FriendRequest{}).
			Where("id = ?", requestID).
			Update("status", "accepted").Error; err != nil {
			return err
		}

		// 创建好友关系（双向）
		friend1 := model.Friend{
			UserID:   request.FromUserID,
			FriendID: request.ToUserID,
		}
		friend2 := model.Friend{
			UserID:   request.ToUserID,
			FriendID: request.FromUserID,
		}

		if err := tx.Create(&friend1).Error; err != nil {
			return err
		}
		if err := tx.Create(&friend2).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return err
	}

	// 事务成功后发送WebSocket通知
	if s.wsService != nil {
		// 获取用户信息
		if err := s.db.First(&fromUser, fromUserID).Error; err == nil {
			if err := s.db.First(&toUser, currentUserID).Error; err == nil {
				fromUserData := map[string]interface{}{
					"id":         fromUser.ID,
					"username":   fromUser.NickName,
					"avatar_url": fromUser.AvatarURL,
				}

				toUserData := map[string]interface{}{
					"id":         toUser.ID,
					"username":   toUser.NickName,
					"avatar_url": toUser.AvatarURL,
				}

				// 通知发送方好友请求被接受
				s.wsService.BroadcastFriendRequest(requestID, fromUserData, toUserData, "", "accept")

				// 也可以发送一个专门的结果通知
				s.wsService.BroadcastFriendRequestResult(requestID, "accepted", toUserData, fromUserID)
			}
		}
	}

	return nil
}

// RejectFriendRequest 拒绝好友请求
func (s *UserService) RejectFriendRequest(requestID, currentUserID uint64) error {
	var fromUserID uint64
	var fromUser, toUser model.User

	// 获取好友请求
	var request model.FriendRequest
	if err := s.db.First(&request, requestID).Error; err != nil {
		return fmt.Errorf("未找到好友请求")
	}

	// 检查当前用户是否有权限拒绝此请求
	if request.ToUserID != currentUserID {
		return fmt.Errorf("无权操作此请求")
	}

	// 保存用户ID用于后续通知
	fromUserID = request.FromUserID

	// 更新请求状态为已拒绝
	err := s.db.Model(&model.FriendRequest{}).
		Where("id = ?", requestID).
		Update("status", "rejected").Error

	if err != nil {
		return err
	}

	// 发送WebSocket通知
	if s.wsService != nil {
		// 获取用户信息
		if err := s.db.First(&fromUser, fromUserID).Error; err == nil {
			if err := s.db.First(&toUser, currentUserID).Error; err == nil {
				fromUserData := map[string]interface{}{
					"id":         fromUser.ID,
					"username":   fromUser.NickName,
					"avatar_url": fromUser.AvatarURL,
				}

				toUserData := map[string]interface{}{
					"id":         toUser.ID,
					"username":   toUser.NickName,
					"avatar_url": toUser.AvatarURL,
				}

				// 通知发送方好友请求被拒绝
				s.wsService.BroadcastFriendRequest(requestID, fromUserData, toUserData, "", "reject")

				// 也可以发送一个专门的结果通知
				s.wsService.BroadcastFriendRequestResult(requestID, "rejected", toUserData, fromUserID)
			}
		}
	}

	return nil
}

// GetFriends 获取好友列表
func (s *UserService) GetFriends(userID uint64) ([]model.FriendResponse, error) {
	var friends []model.Friend
	err := s.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&friends).Error
	if err != nil {
		return nil, err
	}

	var responses []model.FriendResponse
	for _, friend := range friends {
		// 获取好友用户信息
		var friendUser model.User
		s.db.First(&friendUser, friend.FriendID)

		response := model.FriendResponse{
			UserID:    userID,
			FriendID:  friend.FriendID,
			Nickname:  friendUser.NickName,
			AvatarURL: friendUser.AvatarURL,
			Remark:    friend.Remark,
			Since:     friend.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		responses = append(responses, response)
	}

	return responses, nil
}

// UpdateFriendRemark 更新好友备注
func (s *UserService) UpdateFriendRemark(userID, friendID uint64, remark string) error {
	// 更新好友备注
	return s.db.Model(&model.Friend{}).
		Where("user_id = ? AND friend_id = ?", userID, friendID).
		Update("remark", remark).Error
}

// DeleteFriend 删除好友
func (s *UserService) DeleteFriend(userID, friendID uint64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 删除双向好友关系
		if err := tx.Where("(user_id = ? AND friend_id = ?) OR (user_id = ? AND friend_id = ?)",
			userID, friendID, friendID, userID).
			Delete(&model.Friend{}).Error; err != nil {
			return err
		}

		// 删除相关的好友请求
		if err := tx.Where("(from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)",
			userID, friendID, friendID, userID).
			Delete(&model.FriendRequest{}).Error; err != nil {
			return err
		}

		return nil
	})
}
