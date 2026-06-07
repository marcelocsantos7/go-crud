package main

import (
	"github.com/gin-gonic/gin"
	"github.com/marcelocsantos7/go-crud/controllers"
	"github.com/marcelocsantos7/go-crud/initializers"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDb()
}

func main() {
	route := gin.Default()

	route.POST("/posts", controllers.PostsCreate)
	route.GET("/posts", controllers.PostsIndex)

	route.Run()
}
