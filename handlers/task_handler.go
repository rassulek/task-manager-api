package handlers

import (
	"strconv"
	"taskmanager/config"
	"taskmanager/models"

	"github.com/gin-gonic/gin"
)

func CreateTask(c *gin.Context) {
	var task models.Task
	c.BindJSON(&task)

	if task.Title == "" {
		c.JSON(400, gin.H{"error": "title required"})
		return
	}

	config.DB.Create(&task)
	c.JSON(200, task)
}

func GetTasks(c *gin.Context) {
	var tasks []models.Task

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit := 5
	offset := (page - 1) * limit

	status := c.Query("status")

	query := config.DB

	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Limit(limit).Offset(offset).Find(&tasks)

	c.JSON(200, tasks)
}

func GetTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task

	config.DB.First(&task, id)

	if task.ID == 0 {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	c.JSON(200, task)
}

func UpdateTask(c *gin.Context) {
	id := c.Param("id")
	var task models.Task

	config.DB.First(&task, id)
	c.BindJSON(&task)

	config.DB.Save(&task)
	c.JSON(200, task)
}

func DeleteTask(c *gin.Context) {
	id := c.Param("id")
	config.DB.Delete(&models.Task{}, id)

	c.JSON(200, gin.H{"message": "deleted"})
}
