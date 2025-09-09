package main

import (
	"flag"
	"go_server/config"
	"go_server/router"
	"log"
)

func main() {
	// 解析命令行参数
	port := flag.String("port", "8092", "服务器端口")
	flag.Parse()

	// 加载配置
	if err := config.Load(); err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化数据库
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 初始化Redis
	_, err = config.InitRedis()
	if err != nil {
		log.Printf("Warning: Failed to connect to Redis: %v", err)
	}

	// 设置路由
	r := router.SetupRouter(db)

	// 启动服务器
	addr := ":" + *port
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
