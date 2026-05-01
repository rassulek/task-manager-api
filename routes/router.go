package routes

import (
	"taskmanager/handlers"
	"taskmanager/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/tasks", handlers.GetTasks)
		auth.POST("/tasks", handlers.CreateTask)
		auth.GET("/tasks/:id", handlers.GetTask)
		auth.PUT("/tasks/:id", handlers.UpdateTask)
		auth.DELETE("/tasks/:id", handlers.DeleteTask)

		auth.GET("/boards", handlers.GetBoards)
		auth.POST("/boards", handlers.CreateBoard)

		auth.GET("/tasks/favorites", handlers.GetFavorites)
		auth.PUT("/tasks/:id/favorites", handlers.AddFavorite)
		auth.DELETE("/tasks/:id/favorites", handlers.DeleteFavorite)

		auth.GET("/external/quote", handlers.GetQuote)
	}

	return r
}
