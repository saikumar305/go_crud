package main

import (
	"gin/api/contollers"
	"gin/api/models"

	"github.com/gin-gonic/gin"
)




func main() {

	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})
	r.GET("/", func(c *gin.Context) {
		c.String(200, "Hello, World!")
	})

	models.ConnectDatabase()

	r.GET("/todos", contollers.GetTodos)
	r.POST("/todos", contollers.CreateTodo)
	r.GET("/todos/:id", contollers.GetTodo)
	r.PUT("/todos/:id", contollers.UpdateTodo)
	r.DELETE("/todos/:id", contollers.DeleteTodo)

	r.Run() // listen and serve on 0.0.0.0:8080
}

