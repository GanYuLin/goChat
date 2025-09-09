package errors

import (
	"fmt"
	"net/http"
)

// ErrorCode 错误码类型
type ErrorCode int

const (
	// 系统级错误码 (1000-1999)
	ErrInternalServer ErrorCode = 1000 + iota
	ErrInvalidRequest
	ErrUnauthorized
	ErrForbidden
	ErrNotFound

	// 用户相关错误码 (2000-2999)
	ErrUserNotFound ErrorCode = 2000 + iota
	ErrUserAlreadyExists
	ErrInvalidPassword
	ErrInvalidToken
	ErrTokenExpired

	// 角色相关错误码 (3000-3999)
	ErrRoleNotFound ErrorCode = 3000 + iota
	ErrRoleAlreadyExists
	ErrRoleInUse

	// 权限相关错误码 (4000-4999)
	ErrPermissionNotFound ErrorCode = 4000 + iota
	ErrPermissionAlreadyExists
	ErrPermissionInUse
)

// Error 自定义错误类型
type Error struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Err     error     `json:"-"`
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// New 创建新的错误
func New(code ErrorCode, message string) *Error {
	return &Error{
		Code:    code,
		Message: message,
	}
}

// Wrap 包装已有错误
func Wrap(code ErrorCode, message string, err error) *Error {
	return &Error{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// HTTPStatusCode 获取HTTP状态码
func (e *Error) HTTPStatusCode() int {
	switch e.Code {
	case ErrInternalServer:
		return http.StatusInternalServerError
	case ErrInvalidRequest:
		return http.StatusBadRequest
	case ErrUnauthorized:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

// IsNotFound 检查是否是未找到错误
func (e *Error) IsNotFound() bool {
	return e.Code == ErrNotFound ||
		e.Code == ErrUserNotFound ||
		e.Code == ErrRoleNotFound ||
		e.Code == ErrPermissionNotFound
}

// IsAlreadyExists 检查是否是已存在错误
func (e *Error) IsAlreadyExists() bool {
	return e.Code == ErrUserAlreadyExists ||
		e.Code == ErrRoleAlreadyExists ||
		e.Code == ErrPermissionAlreadyExists
}

// IsUnauthorized 检查是否是未授权错误
func (e *Error) IsUnauthorized() bool {
	return e.Code == ErrUnauthorized ||
		e.Code == ErrInvalidToken ||
		e.Code == ErrTokenExpired
}

// IsForbidden 检查是否是禁止访问错误
func (e *Error) IsForbidden() bool {
	return e.Code == ErrForbidden
}

// IsInvalidRequest 检查是否是无效请求错误
func (e *Error) IsInvalidRequest() bool {
	return e.Code == ErrInvalidRequest
}

// IsInternalServer 检查是否是服务器内部错误
func (e *Error) IsInternalServer() bool {
	return e.Code == ErrInternalServer
} 