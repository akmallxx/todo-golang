package main

import (
	"todo-api/controllers"
	"todo-api/database"
	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {
	database.Connect()

	r := gin.Default()
	r.Use(cors.Default()) // Enable CORS for all routes

	r.GET("/todos", controllers.GetTodos)
	r.POST("/todos", controllers.CreateTodo)
	r.PUT("/todos/:id", controllers.UpdateTodo)
	r.DELETE("/todos/:id", controllers.DeleteTodo)

	r.Run(":8080")
}
