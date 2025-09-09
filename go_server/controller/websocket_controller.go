package controller

import (
	"go_server/middleware"
	"go_server/service"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WebSocketController 处理WebSocket连接
type WebSocketController struct {
	wsService *service.WebSocketService
}

// NewWebSocketController 创建WebSocket控制器
func NewWebSocketController(wsService *service.WebSocketService) *WebSocketController {
	return &WebSocketController{
		wsService: wsService,
	}
}

// HandleWebSocket 处理WebSocket连接请求
// @Summary WebSocket连接
// @Description 建立实时聊天WebSocket连接
// @Tags 聊天
// @Param token query string true "认证令牌"
// @Param client_id query string false "客户端ID"
// @Success 101 {string} string "Switching Protocols"
// @Failure 401 {object} map[string]interface{}
// @Router /ws [get]
func (c *WebSocketController) HandleWebSocket(ctx *gin.Context) {
	// 从上下文中获取用户ID(通过JWT中间件注入)
	userID, exists := ctx.Get("user_id")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code":    401,
			"message": "未认证",
		})
		return
	}

	// 获取客户端ID
	clientID := ctx.Query("client_id")
	if clientID == "" {
		clientID = "default-" + randomString(8)
	}

	// 设置WebSocket升级器
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		// 允许所有跨域请求(生产环境应该限制)
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	// 升级HTTP连接为WebSocket连接
	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}

	// 处理WebSocket连接
	c.wsService.HandleConnection(conn, userID.(uint64), clientID)
}

// randomString 生成随机字符串
func randomString(length int) string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = chars[time.Now().UnixNano()%int64(len(chars))]
		time.Sleep(1 * time.Nanosecond)
	}
	return string(result)
}

// 创建WebSocket路由处理
func RegisterWebSocketRoutes(r *gin.Engine, wsController *WebSocketController) {
	// WebSocket路由
	r.GET("/ws", middleware.JWTAuth(), wsController.HandleWebSocket)
}
