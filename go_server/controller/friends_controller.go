package controller

import (
	"go_server/model"
	"go_server/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type FriendsController struct {
	userService *service.UserService
}

func NewFriendsController(userService *service.UserService) *FriendsController {
	return &FriendsController{
		userService: userService,
	}
}

// SendFriendRequest 发送好友请求
func (c *FriendsController) SendFriendRequest(ctx *gin.Context) {
	var req model.SendFriendRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": err.Error()})
		return
	}

	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	// 检查是否已经是好友
	isFriend, err := c.userService.CheckFriendship(currentUserID, req.ToUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "检查好友关系失败"})
		return
	}
	if isFriend {
		ctx.JSON(http.StatusConflict, gin.H{"code": 10001, "message": "已经是好友"})
		return
	}

	// 检查是否已经发送过请求
	hasRequest, err := c.userService.CheckFriendRequest(currentUserID, req.ToUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "检查好友请求失败"})
		return
	}
	if hasRequest {
		ctx.JSON(http.StatusConflict, gin.H{"code": 10001, "message": "已经发送过好友请求"})
		return
	}

	// 发送好友请求
	requestID, err := c.userService.SendFriendRequest(currentUserID, req.ToUserID, req.Message)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "发送好友请求失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"request_id": requestID,
		},
	})
}

// GetFriendRequests 获取好友请求列表
func (c *FriendsController) GetFriendRequests(ctx *gin.Context) {
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	requests, err := c.userService.GetFriendRequests(currentUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "获取好友请求失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"requests": requests,
		},
	})
}

// AcceptFriendRequest 接受好友请求
func (c *FriendsController) AcceptFriendRequest(ctx *gin.Context) {
	requestIDStr := ctx.Param("id")
	requestID, err := strconv.ParseUint(requestIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "无效的请求ID"})
		return
	}

	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	err = c.userService.AcceptFriendRequest(requestID, currentUserID)
	if err != nil {
		if err.Error() == "未找到好友请求" {
			ctx.JSON(http.StatusNotFound, gin.H{"code": 10001, "message": "未找到好友请求"})
			return
		}
		if err.Error() == "无权操作此请求" {
			ctx.JSON(http.StatusForbidden, gin.H{"code": 10001, "message": "无权操作此请求"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "接受好友请求失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "accepted",
	})
}

// RejectFriendRequest 拒绝好友请求
func (c *FriendsController) RejectFriendRequest(ctx *gin.Context) {
	requestIDStr := ctx.Param("id")
	requestID, err := strconv.ParseUint(requestIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "无效的请求ID"})
		return
	}

	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	err = c.userService.RejectFriendRequest(requestID, currentUserID)
	if err != nil {
		if err.Error() == "未找到好友请求" {
			ctx.JSON(http.StatusNotFound, gin.H{"code": 10001, "message": "未找到好友请求"})
			return
		}
		if err.Error() == "无权操作此请求" {
			ctx.JSON(http.StatusForbidden, gin.H{"code": 10001, "message": "无权操作此请求"})
			return
		}
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "拒绝好友请求失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "rejected",
	})
}

// GetFriends 获取好友列表
func (c *FriendsController) GetFriends(ctx *gin.Context) {
	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	friends, err := c.userService.GetFriends(currentUserID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "获取好友列表失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data": gin.H{
			"friends": friends,
		},
	})
}

// UpdateFriend 更新好友信息（如备注）
func (c *FriendsController) UpdateFriend(ctx *gin.Context) {
	friendIDStr := ctx.Param("friend_id")
	friendID, err := strconv.ParseUint(friendIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "无效的好友ID"})
		return
	}

	var req struct {
		Remark string `json:"remark"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "参数错误"})
		return
	}

	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	err = c.userService.UpdateFriendRemark(currentUserID, friendID, req.Remark)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "更新好友信息失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "updated",
	})
}

// DeleteFriend 删除好友
func (c *FriendsController) DeleteFriend(ctx *gin.Context) {
	friendIDStr := ctx.Param("friend_id")
	friendID, err := strconv.ParseUint(friendIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "无效的好友ID"})
		return
	}

	userID, _ := ctx.Get("user_id")
	currentUserID := userID.(uint64)

	err = c.userService.DeleteFriend(currentUserID, friendID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "删除好友失败"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "deleted",
	})
}
