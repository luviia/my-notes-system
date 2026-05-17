package main

import (
	"log"

	"github.com/luviia/my-notes-backend/config"
	"github.com/luviia/my-notes-backend/routes"
	"github.com/luviia/my-notes-backend/services"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.MaxMultipartMemory = 32 << 20

	config.InitDB()
	if err := services.InitObjectStorage(); err != nil {
		log.Fatal("对象存储初始化失败：", err)
	}
	// 注册路由
	routes.RegisterRoutes(r)
	r.Run(":8080")
}
