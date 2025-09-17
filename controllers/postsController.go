package controllers

import (
	intializers "main/Intializers"
	"main/models"

	"github.com/gin-gonic/gin"
)

func PostsCreate(ctx *gin.Context) {

	var body struct {
		Body  string
		Title string
	}
	ctx.BindJSON(&body)

	posts := models.Post{Title: body.Title, Body: body.Body}
	result := intializers.DB.Create(&posts)

	if result.Error != nil {
		ctx.Status(400)
		return
	}
	ctx.JSON(200, gin.H{
		"posts": posts,
	})

}

func PostIndex(ctx *gin.Context) {

	var postss []models.Post

	intializers.DB.Find(&postss)
	ctx.JSON(200, gin.H{
		"posts": postss,
	})

}

func PostBYindex(ctx *gin.Context) {

	id := ctx.Param("id")

	var postss []models.Post

	intializers.DB.First(&postss, id)
	ctx.JSON(200, gin.H{
		"posts": postss,
	})

}
func Postupdate(ctx *gin.Context) {

	id := ctx.Param("id")

	var body struct {
		Body  string
		Title string
	}
	ctx.BindJSON(&body)

	var post models.Post
	intializers.DB.First(&post, id)
	intializers.DB.Model(&post).Updates(models.Post{Title: body.Title, Body: body.Body})

	ctx.JSON(200, gin.H{
		"posts": post,
	})

}
func PostDelete(ctx *gin.Context) {
	id := ctx.Param("id")

	var post models.Post
	intializers.DB.Delete(&post, id)

	ctx.Status(200)

}
