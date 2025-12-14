package main

import (
	"fmt"

	"github.com/filipdjukic96/MagicStream/Server/MagicStreamServer/controllers"
	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, MagicStream movies!")
	})

	router.GET("/movies", controllers.GetMovies())
	router.GET("/movie/:imdbID", controllers.GetMovie())

	if err := router.Run(":8080"); err != nil {
		fmt.Println("Starting server on port 8080 failed:", err)
	}
}
