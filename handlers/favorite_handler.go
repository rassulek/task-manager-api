package handlers

import (
	"strconv"
	"taskmanager/config"
	"taskmanager/models"

	"github.com/gin-gonic/gin"
)

func AddFavorite(c *gin.Context) {
	userID := c.GetUint("user_id")
	taskID, _ := strconv.Atoi(c.Param("id"))

	fav := models.Favorite{
		UserID: userID,
		TaskID: uint(taskID),
	}

	config.DB.Create(&fav)

	c.JSON(200, gin.H{"message": "added"})
}

func GetFavorites(c *gin.Context) {
	userID := c.GetUint("user_id")
	var favs []models.Favorite

	config.DB.Where("user_id = ?", userID).Find(&favs)

	c.JSON(200, favs)
}

func DeleteFavorite(c *gin.Context) {
	userID := c.GetUint("user_id")
	taskID := c.Param("id")

	config.DB.Where("user_id=? AND task_id=?", userID, taskID).
		Delete(&models.Favorite{})

	c.JSON(200, gin.H{"message": "removed"})
}
