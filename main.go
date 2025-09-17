package main

import (
	intializers "main/Intializers"
	"main/controllers"
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	intializers.LoadEnvVariables()
	intializers.ConnectToDB()
	// If you have a migration function, call it here, e.g.:
	// intializers.MigrateDB()
	// Otherwise, remove the undefined migrates.main() line.
	intializers.SyncDatabase() // <--- add this

}
func main() {
	r := gin.Default()
	r.POST("/posts", controllers.PostsCreate)

	r.GET("/posts", controllers.PostIndex)
	r.GET("/posts/:id", controllers.PostBYindex)
	r.PUT("/posts/:id", controllers.Postupdate)
	r.DELETE("/posts/:id", controllers.PostDelete)
	// Read port from .env
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // fallback if PORT is not set
	}

	// Run server with that port
	r.Run(":" + port)

}
