package controller

import (
	"fmt"
	"go_server/model"
	"go_server/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	authService *service.AuthService
}

func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// SendCode 发送验证码
// @Summary 发送验证码
// @Description 发送手机验证码接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body model.SendCodeRequest true "验证码请求信息"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /user/send-code [post]
func (c *AuthController) SendCode(ctx *gin.Context) {
	var req model.SendCodeRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "请求参数错误"})
		return
	}

	err := c.authService.SendVerificationCode(req.PhoneNumber, req.Type)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			ctx.JSON(serviceErr.Code, gin.H{"code": 10001, "message": serviceErr.Message})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "服务器内部错误"})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "验证码已发送",
	})
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body model.LoginRequest true "登录信息"
// @Success 200 {object} model.AuthResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req model.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "请求参数错误"})
		return
	}

	response, err := c.authService.Login(req)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			ctx.JSON(serviceErr.Code, gin.H{"code": 10001, "message": serviceErr.Message})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "服务器内部错误"})
		}
		return
	}
	if response.User.AvatarURL == "" {
		response.User.AvatarURL = "https://design.gemcoder.com/staticResource/echoAiSystemImages/d9196494b8aae8d99fc97c4d926a76dd.png"
	}

	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    response,
	})
}

// Register 用户注册
// @Summary 用户注册
// @Description 用户注册接口
// @Tags 认证
// @Accept json
// @Produce json
// @Param request body model.RegisterRequest true "注册信息"
// @Success 200 {object} model.AuthResponse
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req model.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "请求参数错误"})
		return
	}
	response, err := c.authService.Register(req)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			ctx.JSON(serviceErr.Code, gin.H{"code": 10001, "message": serviceErr.Message})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "服务器内部错误"})
		}
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "ok",
		"data":    response,
	})
}

// Profile 获取用户个人信息
func (a *AuthController) Profile(ctx *gin.Context) {
	userIDInterface, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "无效的用户认证"})
		return
	}

	userID, ok := userIDInterface.(uint64)
	if !ok {
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": "无效的用户ID类型"})
		return
	}

	user, err := a.authService.GetUserByID(userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "获取用户信息失败"})
		return
	}

	// 返回用户信息，隐藏敏感字段
	ctx.JSON(http.StatusOK, gin.H{
		"user_id":    user.UserID,
		"username":   user.NickName,
		"nickname":   user.NickName, // 昵称使用 NickName 字段
		"email":      user.Email,
		"phone":      user.Phone,
		"avatar_url": user.AvatarURL,
		"bio":        user.Bio,
		"gender":     user.Gender,
		"status":     user.Status,
	})
}

// UpdateProfile 更新用户信息
// @Summary 更新用户信息
// @Description 更新当前登录用户信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body map[string]interface{} true "更新信息"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Router /auth/profile [put]
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 10001, "message": "未认证"})
		return
	}

	// 将 userID 转换为 uint64
	var uid uint64
	switch v := userID.(type) {
	case uint64:
		uid = v
	case int64:
		uid = uint64(v)
	case int:
		uid = uint64(v)
	case float64:
		uid = uint64(v)
	default:
		ctx.JSON(http.StatusUnauthorized, gin.H{"code": 10001, "message": "无效的用户ID"})
		return
	}

	// 解析请求体
	var updateData map[string]interface{}
	if err := ctx.ShouldBindJSON(&updateData); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "请求参数错误"})
		return
	}

	// 检查是否包含禁止修改的字段
	prohibitedFields := []string{"username", "nickname", "user_id"}
	for _, field := range prohibitedFields {
		if _, exists := updateData[field]; exists {
			ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": fmt.Sprintf("字段 %s 不允许修改", field)})
			return
		}
	}

	// 构造 UpdateUserRequest
	var req model.UpdateUserRequest
	if v, ok := updateData["username"]; ok {
		if s, ok := v.(string); ok {
			req.Username = s
		}
	}
	if v, ok := updateData["avatar_url"]; ok {
		if s, ok := v.(string); ok {
			req.AvatarURL = s
		}
	}
	if v, ok := updateData["bio"]; ok {
		if s, ok := v.(string); ok {
			req.Bio = s
		}
	}
	if v, ok := updateData["email"]; ok {
		if s, ok := v.(string); ok {
			req.Email = s
		}
	}
	// 只允许更新这四个字段
	if req.Username == "" && req.AvatarURL == "" && req.Bio == "" && req.Email == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"code": 10001, "message": "没有可更新的字段"})
		return
	}
	// 更新用户信息
	user, err := c.authService.UpdateUser(uid, req)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			ctx.JSON(serviceErr.Code, gin.H{"code": 10001, "message": serviceErr.Message})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"code": 10001, "message": "服务器内部错误"})
		}
		return
	}

	// 返回更新后的用户信息
	ctx.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"user": gin.H{
			"id":         user.ID,
			"user_id":    user.UserID,
			"username":   user.NickName,
			"email":      user.Email,
			"phone":      user.Phone,
			"avatar_url": user.AvatarURL,
			"bio":        user.Bio,
			"gender":     user.Gender,
			"status":     user.Status,
		},
	})
}
