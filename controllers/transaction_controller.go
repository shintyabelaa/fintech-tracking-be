// controllers/transaction_controller.go
package controllers

import (
	"fintech-be/database"
	"fintech-be/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

/* CREATE */
func CreateTransaction(c *gin.Context) {
	var input models.Transaction

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Create(&input)
	c.JSON(http.StatusOK, input)
}

/* READ ALL */
func GetTransactions(c *gin.Context) {
	var transactions []models.Transaction
	database.DB.Find(&transactions)

	c.JSON(http.StatusOK, transactions)
}

/* READ ONE */
func GetTransaction(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction

	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	c.JSON(http.StatusOK, transaction)
}

/* UPDATE */
func UpdateTransaction(c *gin.Context) {
	id := c.Param("id")
	var transaction models.Transaction

	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
		return
	}

	var input models.Transaction
	c.ShouldBindJSON(&input)

	database.DB.Model(&transaction).Updates(input)

	c.JSON(http.StatusOK, transaction)
}

/* DELETE */
func DeleteTransaction(c *gin.Context) {
	id := c.Param("id")

	database.DB.Delete(&models.Transaction{}, id)

	c.JSON(http.StatusOK, gin.H{"message": "Deleted"})
}
