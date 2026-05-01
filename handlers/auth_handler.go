package handlers

import (
	"taskmanager/config"
	"taskmanager/models"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

var SECRET = []byte("secret")

func Register(c *gin.Context) {
	var user models.User
	c.BindJSON(&user)

	if user.Email == "" || user.Password == "" {
		c.JSON(400, gin.H{"error": "email/password required"})
		return
	}

	config.DB.Create(&user)
	c.JSON(200, user)
}

func Login(c *gin.Context) {
	var input models.User
	var user models.User

	c.BindJSON(&input)

	config.DB.Where("email = ?", input.Email).First(&user)

	if user.ID == 0 || user.Password != input.Password {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
	})

	t, _ := token.SignedString(SECRET)

	c.JSON(200, gin.H{"token": t})
}
