package handlers

import (
	"taskmanager/config"
	"taskmanager/models"

	"github.com/gin-gonic/gin"
)

func CreateBoard(c *gin.Context) {
	var board models.Board
	c.BindJSON(&board)

	config.DB.Create(&board)
	c.JSON(200, board)
}

func GetBoards(c *gin.Context) {
	var boards []models.Board
	config.DB.Find(&boards)

	c.JSON(200, boards)
}
