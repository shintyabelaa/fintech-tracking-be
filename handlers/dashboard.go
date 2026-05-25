package handlers

import (
	"github.com/gin-gonic/gin"
)

func GetDashboard(c *gin.Context) {
	userID, _ := c.Get("user_id")

	c.JSON(200, gin.H{
		"message": "Protected route",
		"user_id": userID,
	})

}
