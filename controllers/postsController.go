package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/marcelocsantos7/go-crud/initializers"
	"github.com/marcelocsantos7/go-crud/models"
)

func PostsCreate(c *gin.Context) {
	// Get data off requisition
	var body struct {
		Body 	string
		Title 	string
	}

	c.Bind(&body)

	// Create a post - hardcoded
	post := models.Post{Title: body.Title, Body: body.Body }

	result := initializers.DB.Create(&post)

	if result.Error != nil {
		c.Status(400)
		return 
	}

	// Return it 
	c.JSON(200, gin.H{
		"post": post,
	})
}

func PostsIndex(c *gin.Context) {
	// Get the posts
	var posts []models.Post;
	initializers.DB.Find(&posts)

	// Respond with them
	c.JSON(200, gin.H{
		"posts": posts,
	})

}