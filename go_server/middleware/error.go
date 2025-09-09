package middleware

import (
	"go_server/errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorHandler 错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 检查是否有错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last().Err
			switch e := err.(type) {
			case *errors.Error:
				// 处理自定义错误
				c.JSON(e.HTTPStatusCode(), gin.H{
					"code":    e.Code,
					"message": e.Message,
				})
			default:
				// 处理未知错误
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    errors.ErrInternalServer,
					"message": "服务器内部错误",
				})
			}
			return
		}
	}
}

// Recovery 恢复中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录错误日志
				c.Error(errors.Wrap(errors.ErrInternalServer, "服务器内部错误", nil))
				c.Abort()
			}
		}()
		c.Next()
	}
}
