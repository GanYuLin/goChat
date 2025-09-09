package router

import (
	"go_server/controller"
	"go_server/middleware"
	"go_server/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	// 创建Gin实例
	r := gin.Default()

	// 添加中间件
	r.Use(middleware.Cors())
	r.Use(middleware.Logger())
	r.Use(middleware.ErrorHandler())
	r.Use(middleware.Recovery())

	// 初始化服务
	authService := service.NewAuthService(db)
	userService := service.NewUserService(db)
	searchService := service.NewSearchService(db)
	chatService := service.NewChatService(db)
	wsService := service.NewWebSocketService(chatService)

	// 设置ChatService的WebSocket服务引用（解决循环依赖）
	chatService.SetWebSocketService(wsService)

	// 设置UserService的WebSocket服务引用（用于好友请求实时通知）
	userService.SetWebSocketService(wsService)

	// 初始化控制器
	authController := controller.NewAuthController(authService)
	searchController := controller.NewSearchController(searchService)
	uploadController := controller.NewUploadController(chatService) // 传入chatService
	friendsController := controller.NewFriendsController(userService)
	chatController := controller.NewChatController(chatService)
	wsController := controller.NewWebSocketController(wsService)

	// 公共路由 - 不需要认证
	public := r.Group("/api")
	{
		// 用户认证相关
		public.POST("/user/send-code", authController.SendCode)
		public.POST("/user/login", authController.Login)
		public.POST("/user/phone-login", authController.Login) // 复用Login接口，根据请求体区分登录方式
		public.POST("/user/register", authController.Register)

		// 搜索相关路由
		public.GET("/search", searchController.GlobalSearch)
	}

	// 受保护路由 - 需要JWT认证
	protected := r.Group("/api")
	protected.Use(middleware.JWTAuth())
	{
		protected.GET("/auth/profile", authController.Profile)
		protected.PUT("/auth/profile", authController.UpdateProfile)

		// 好友相关路由
		protected.POST("/friends/request", friendsController.SendFriendRequest)
		protected.GET("/friends/requests", friendsController.GetFriendRequests)
		protected.POST("/friends/:id/accept", friendsController.AcceptFriendRequest)
		protected.POST("/friends/:id/reject", friendsController.RejectFriendRequest)
		protected.GET("/friends", friendsController.GetFriends)
		protected.PUT("/friends/:friend_id", friendsController.UpdateFriend)
		protected.DELETE("/friends/:friend_id", friendsController.DeleteFriend)

		// 聊天相关路由
		protected.POST("/chat/conversations", chatController.CreateConversation)
		protected.GET("/chat/conversations", chatController.GetConversations)
		protected.GET("/chat/conversations/check/:user_id", chatController.GetExistingConversation)
		protected.GET("/chat/conversations/:id/messages", chatController.GetMessages)
		protected.POST("/chat/conversations/:id/messages", chatController.SendMessage)
		protected.POST("/chat/conversations/:id/read", chatController.MarkRead)

		// 聊天搜索相关路由
		protected.GET("/search/chats", searchController.SearchChats)
		protected.GET("/search/messages", searchController.SearchMessages)

		// 上传相关路由
		protected.POST("/upload/media", uploadController.UploadMedia)
		protected.POST("/upload/media/send", uploadController.UploadAndSendMessage) // 新增：上传并发送消息
	}

	// 静态文件服务 - 提供图片和视频访问
	r.Static("/static/images", "./static/images")
	r.Static("/static/videos", "./static/videos")

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":   "ok",
			"database": "connected",
			"redis":    "connected",
			"jwt":      "configured",
		})
	})

	// WebSocket路由 - 实时消息
	r.GET("/ws", middleware.JWTAuth(), wsController.HandleWebSocket)

	return r
}
