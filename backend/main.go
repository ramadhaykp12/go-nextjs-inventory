// main.go
package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"inventaris-backend/config"
	"inventaris-backend/routes"
)

func main() {
	config.ConnectDB() // Inisialisasi DB

	r := gin.Default()
	r.Use(cors.Default())

	routes.SetupRoutes(r) // Inisialisasi Routing

	r.Run(":8080")
}