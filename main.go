package main

import (
	"github.com/luviia/my-notes-backend/config"
	"github.com/luviia/my-notes-backend/routes"
	
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	config.InitDB()
	// 注册路由
	routes.RegisterRoutes(r)
	r.Run(":8080")
}
