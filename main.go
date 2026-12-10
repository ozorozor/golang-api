package main

import (
	"api/config"
	"api/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/register", handler.Register)
		api.POST("/login", handler.Login)

		api.GET("/tasks", handler.GetTasks)
		api.POST("/tasks", handler.PostTask)
	}

	r.Run(":8080")
}
