package main

import (
	"log"
	"net/http"
	"todo-api/internal/routes"

	"github.com/gin-gonic/gin"
)

func main(){
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Server is healthy",
		})
	})

	routes.RegisterRoutes(router)

	log.Fatal(router.Run(":8080"))
}