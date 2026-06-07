package main

import (
	"github.com/marcelocsantos7/go-crud/initializers"
	"github.com/marcelocsantos7/go-crud/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDb()
}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})
}
