package routers

import (
	"formative-13/controllers"

	"github.com/gin-gonic/gin"
)

func StartServer() *gin.Engine {
	r := gin.Default()

	r.POST("/cinemas", controllers.CreateCinema)
	r.GET("/cinemas", controllers.GetAllCinemas)
	r.GET("/cinemas/:id", controllers.GetCinemaByID)
	r.PUT("/cinemas/:id", controllers.UpdateCinema)
	r.DELETE("/cinemas/:id", controllers.DeleteCinema)

	return r
}
