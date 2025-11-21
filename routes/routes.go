package routes

import (
	"net/http"

	"github.com/AFelipeTrujillo/go-todo/handlers"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func SetupRoutes(router *gin.Engine, client *mongo.Client) {
	handlers.InitCollection(client)

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "pong"})
	})

	api := router.Group("/api/v1")
	{
		api.GET("/todo", handlers.GetTodos)
		api.GET("/todo/:id", handlers.GetTodo)
		api.POST("/todo", handlers.CreateTodo)
		api.PUT("/todo/:id", handlers.UpdateTodo)
		api.PUT("/todo/:id/complete", handlers.CompleteTodo)
		api.DELETE("/todo/:id", handlers.DeleteTodo)
	}

}
