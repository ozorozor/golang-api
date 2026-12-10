package handler

import (
	"api/models"
	"api/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetTasks(c *gin.Context) {
	data := service.FetchAllTasks()
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   data,
	})
}

func PostTask(c *gin.Context) {
	var input models.Task
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newTask, err := service.AddNewTask(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "created",
		"data":   newTask,
	})
}
