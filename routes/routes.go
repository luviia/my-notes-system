package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/luviia/my-notes-backend/controllers"
	"github.com/luviia/my-notes-backend/utils"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.POST("/login", controllers.Login)
		api.POST("/register", controllers.Register)
		api.GET("/assets/:id/:token", controllers.GetAsset)
	}

	auth := api.Group("/")
	auth.Use(utils.AuthMiddleware())
	{
		auth.GET("/notes", controllers.GetNotes)
		auth.GET("/notes/search", controllers.SearchNotes)
		auth.GET("/notes/:id", controllers.GetNote)
		auth.GET("/notes/:id/backlinks", controllers.GetBacklinks)
		auth.POST("/notes", controllers.CreateNote)
		auth.PUT("/notes/:id", controllers.UpdateNote)
		auth.DELETE("/notes/:id", controllers.DeleteNote)

		auth.GET("/folders", controllers.GetFolders)
		auth.POST("/folders", controllers.CreateFolder)
		auth.PUT("/folders/:id", controllers.UpdateFolder)
		auth.PATCH("/folders/:id/move", controllers.MoveFolder)
		auth.DELETE("/folders/:id", controllers.DeleteFolder)

		auth.GET("/graph", controllers.GetGraph)

		auth.POST("/assets", controllers.UploadAsset)
		auth.DELETE("/assets/:id", controllers.DeleteAsset)
	}

	admin := api.Group("/admin")
	admin.Use(utils.AuthMiddleware(), utils.AdminMiddleware())
	{
		admin.GET("/users", controllers.GetAdminUsers)
		admin.DELETE("/users/:id", controllers.DeleteUserByAdmin)
		admin.PUT("/users/:id/password", controllers.ResetUserPasswordByAdmin)
	}
}
