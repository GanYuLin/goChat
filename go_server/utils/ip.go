package utils

import "github.com/gin-gonic/gin"

// GetClientIP 获取请求的客户端IP
func GetClientIP(c *gin.Context) string {
	ip := c.ClientIP()
	return ip
}
