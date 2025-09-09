package middleware

import (
	"go_server/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		var token string

		// 首先尝试从Header获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				token = parts[1]
			}
		}

		// 如果Header中没有token，尝试从query参数获取（用于WebSocket）
		if token == "" {
			token = c.Query("token")
		}

		// 如果还是没有token，返回错误
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "10001",
				"message": "未提供认证信息",
			})
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    "10003",
				"message": "无效的token: " + err.Error(),
			})
			c.Abort()
			return
		}

		// 将用户信息存储到上下文中
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)

		c.Next()
	}
}
