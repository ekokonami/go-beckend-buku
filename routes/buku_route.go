package routes

import (
	"go-backend-buku/controllers"
	"github.com/gin-gonic/gin"
)

func BukuRoutes(r *gin.Engine) {
	buku := r.Group("/buku")
	{
		buku.GET("/", controllers.GetAllBuku) 
		buku.GET("/:id", controllers.GetBukuByID)
		buku.POST("/create", controllers.CreateBuku)
		buku.POST("/update/:id", controllers.UpdateBuku)
		buku.DELETE("/delete/:id", controllers.DeleteBuku)

	}
}

