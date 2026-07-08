// routes/routes.go
package routes

import (
	"github.com/gin-gonic/gin"
	"inventaris-backend/controllers"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/barang", controllers.GetBarang)
	r.POST("/barang", controllers.CreateBarang)
	r.PUT("/barang/:id", controllers.UpdateBarang)    // Edit
	r.DELETE("/barang/:id", controllers.DeleteBarang) // Delete
}