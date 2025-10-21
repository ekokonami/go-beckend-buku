package routes

import (
	"go-backend-buku/controllers"
	"github.com/gin-gonic/gin"
)

func GenreRoutes(r *gin.Engine) {
	genre := r.Group("/genre")
	{
		genre.GET("/", controllers.GetAllGenre) 
		genre.POST("/create", controllers.CreateGenre)
		genre.GET("/:id", controllers.GetGenreByID)  // ambil genre berdasarkan ID
		genre.POST("/update/:id", controllers.UpdateGenre)  // update genre berdasarkan ID
		genre.DELETE("/delete/:id", controllers.DeleteGenre)  // delete genre berdasarkan ID

	}
}

