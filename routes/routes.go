package routes

import (
	"fintech-be/controllers"
	"fintech-be/handlers"
	"fintech-be/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	// Public route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API is running 🚀",
		})
	})

	api := r.Group("/api")

	// ✅ PUBLIC routes
	{
		api.POST("/transactions", controllers.CreateTransaction)
		api.GET("/transactions", controllers.GetTransactions)
		api.PATCH("/transactions/:id", controllers.UpdateTransaction)
		api.DELETE("/transactions/:id", controllers.DeleteTransaction)
	}

	// ✅ PROTECTED
	protected := api.Group("")
	protected.Use(middleware.ClerkAuthMiddleware())

	{
		protected.GET("/dashboard", handlers.GetDashboard)
	}
}
