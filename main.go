package main

import (
	"os"
	"fmt"
	"go-backend-buku/config"
	"github.com/gin-gonic/gin"
	"go-backend-buku/routes"
)

func main() {
	// Inisialisasi router
	r := gin.Default()
	r.SetTrustedProxies(nil)

	// Koneksi ke database
	config.ConnectDB()

	// Routing
	routes.GenreRoutes(r)
	routes.BukuRoutes(r)

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "API Kontak Golang aktif!",
		})
	})

	// folder images di public bisa diakses
	r.Static("/images", "./public/images")

		port := os.Getenv("PORT")
	if port == "" {
		port = "3000" // default local
	}

	fmt.Println("Server running on port:", port)
	r.Run(":" + port)
}
