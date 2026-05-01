package handlers

import (
	"net/http"
	"taskmanager/services"

	"github.com/gin-gonic/gin"
)

func GetQuote(c *gin.Context) {
	data := services.GetQuote()
	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}
