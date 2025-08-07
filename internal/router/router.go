package router

import (
	"user/internal/controller"

	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/users/:id", controller.GetUser)
	r.GET("/users", controller.GetAllUsers)
	r.POST("/users", controller.CreateUser)
	r.DELETE("/users/:id", controller.DeleteUser)

	return r
}
