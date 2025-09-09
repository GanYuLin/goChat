package service

import (
	"fmt"
	"go_server/model"
	"go_server/utils"
	"time"

	"gorm.io/gorm"
)

type AuthService struct {
	db *gorm.DB
}

func NewAuthService(db *gorm.DB) *AuthService {
	return &AuthService{db: db}
}

func (s *AuthService) SendVerificationCode(phoneNumber, codeType string) error {
	// 根据验证码类型进行不同的检查
	if codeType == "login" {
		// 登录验证码：检查用户是否存在
		var user model.User
		if err := s.db.Where("phone = ?", phoneNumber).First(&user).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return &ServiceError{Message: "该手机号未注册，请先注册", Code: 400}
			}
			return err
		}
	} else if codeType == "register" {
		// 注册验证码：检查用户是否已存在
		var user model.User
		if err := s.db.Where("phone = ?", phoneNumber).First(&user).Error; err == nil {
			return &ServiceError{Message: "该手机号已注册，请直接登录", Code: 400}
		}
	}

	// 生成6位随机验证码
	code := "123456" // 实际项目中应该生成随机数

	// 保存验证码到数据库
	verificationCode := model.VerificationCode{
		PhoneNumber: phoneNumber,
		Code:        code,
		Type:        codeType,
		ExpiresAt:   time.Now().Add(5 * time.Minute), // 5分钟有效期
	}

	if err := s.db.Create(&verificationCode).Error; err != nil {
		return err
	}

	// 模拟发送短信
	fmt.Printf("向手机号 %s 发送验证码: %s (类型: %s)\n", phoneNumber, code, codeType)

	return nil
}

func (s *AuthService) Register(req model.RegisterRequest) (*model.AuthResponse, error) {
	// 验证验证码
	var verificationCode model.VerificationCode
	if err := s.db.Where("phone_number = ? AND code = ? AND type = 'register' AND is_used = false AND expires_at > ?",
		req.PhoneNumber, req.Code, time.Now()).First(&verificationCode).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, &ServiceError{Message: "验证码错误或已过期", Code: 401}
		}
		return nil, err
	}

	// 检查手机号是否已注册
	var existingUser model.User
	if err := s.db.Where("phone = ?", req.PhoneNumber).First(&existingUser).Error; err == nil {
		return nil, &ServiceError{Message: "该手机号已注册", Code: 400}
	}

	// 检查昵称是否已存在
	if err := s.db.Where("nickname = ?", req.Nickname).First(&existingUser).Error; err == nil {
		return nil, &ServiceError{Message: "该昵称已被使用", Code: 400}
	}

	// 标记验证码为已使用
	s.db.Model(&verificationCode).Update("is_used", true)

	// 对密码进行哈希处理
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, &ServiceError{Message: "密码处理失败", Code: 500}
	}

	// 生成用户ID
	userID := fmt.Sprintf("user_%d", time.Now().UnixNano())
	currentTime := time.Now().Unix()

	// 创建新用户
	user := model.User{
		UserID:       userID,
		Phone:        req.PhoneNumber,
		NickName:     req.Nickname,
		PasswordHash: hashedPassword,
		AvatarURL:    "https://design.gemcoder.com/staticResource/echoAiSystemImages/d9196494b8aae8d99fc97c4d926a76dd.png",
		Status:       0,
		IsVerified:   0,
		CreatedTime:  currentTime,
		UpdatedTime:  currentTime,
	}

	if err := s.db.Create(&user).Error; err != nil {
		return nil, err
	}

	return s.generateAuthResponse(&user)
}

func (s *AuthService) Login(req model.LoginRequest) (*model.AuthResponse, error) {
	// 根据请求类型，进行不同的登录逻辑
	if req.PhoneNumber != "" && req.Code != "" {
		// 手机验证码登录
		return s.phoneLogin(req)
	} else if req.Nickname != "" && req.Password != "" {
		// 用户名密码登录
		return s.passwordLogin(req)
	} else {
		return nil, &ServiceError{Message: "无效的登录请求", Code: 400}
	}
}

// 手机验证码登录
func (s *AuthService) phoneLogin(req model.LoginRequest) (*model.AuthResponse, error) {
	// 验证验证码
	var verificationCode model.VerificationCode
	if err := s.db.Where("phone_number = ? AND code = ? AND type = 'login' AND is_used = false AND expires_at > ?",
		req.PhoneNumber, req.Code, time.Now()).First(&verificationCode).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, &ServiceError{Message: "验证码错误或已过期", Code: 401}
		}
		return nil, err
	}

	// 检查用户是否存在
	var user model.User
	if err := s.db.Where("phone = ?", req.PhoneNumber).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, &ServiceError{Message: "该手机号未注册，请先注册", Code: 400}
		}
		return nil, err
	}

	// 标记验证码为已使用
	s.db.Model(&verificationCode).Update("is_used", true)

	return s.generateAuthResponse(&user)
}

// 用户名密码登录
func (s *AuthService) passwordLogin(req model.LoginRequest) (*model.AuthResponse, error) {
	// 查找用户
	var user model.User
	if err := s.db.Where("nickname = ?", req.Nickname).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, &ServiceError{Message: "该账号未注册，请先注册", Code: 400}
		}
		return nil, err
	}

	// 验证密码
	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, &ServiceError{Message: "密码错误", Code: 401}
	}

	return s.generateAuthResponse(&user)
}

// 生成认证响应
func (s *AuthService) generateAuthResponse(user *model.User) (*model.AuthResponse, error) {
	// 生成token
	token, err := utils.GenerateToken(user.ID, user.NickName)
	if err != nil {
		return nil, err
	}

	// 构建响应
	response := &model.AuthResponse{
		Token: token,
	}
	response.User.ID = user.ID
	response.User.Username = user.NickName
	response.User.AvatarURL = user.AvatarURL
	response.User.IsExpert = false  // 默认值
	response.User.FollowCount = 0   // 默认值
	response.User.FollowerCount = 0 // 默认值
	response.User.PostCount = 0     // 默认值

	return response, nil
}

// GetUserByID 根据用户ID获取用户详细信息
func (s *AuthService) GetUserByID(userID uint64) (*model.User, error) {
	var user model.User
	err := s.db.Where("id = ?", userID).First(&user).Error
	return &user, err
}

// GetUserByUserID 根据用户标识符获取用户详细信息
func (s *AuthService) GetUserByUserID(userID string) (*model.User, error) {
	var user model.User
	err := s.db.Where("user_id = ?", userID).First(&user).Error
	return &user, err
}

// UpdateUser 更新用户信息
func (s *AuthService) UpdateUser(userID uint64, req model.UpdateUserRequest) (*model.User, error) {
	var user model.User
	if err := s.db.Where("id = ?", userID).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, &ServiceError{Message: "用户不存在", Code: 404}
		}
		return nil, err
	}

	// 赋值
	if req.Username != "" {
		user.NickName = req.Username
	}
	if req.AvatarURL != "" {
		user.AvatarURL = req.AvatarURL
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	user.Bio = req.Bio
	user.UpdatedTime = time.Now().Unix()

	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

type ServiceError struct {
	Message string
	Code    int
}

func (e *ServiceError) Error() string {
	return e.Message
}
