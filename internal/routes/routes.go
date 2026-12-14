package routes

import (
	"todo-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	todos := router.Group("/todos")
	{
		todos.GET("", handlers.GetAllTodos)
		todos.POST("", handlers.CreateTodo)
		todos.GET("/:id", handlers.GetTodoByID)
		todos.PATCH("/:id", handlers.UpdateTodo)
		todos.DELETE("/:id", handlers.DeleteTodo)
	}

	

	// mux.HandleFunc("GET /todos", handlers.GetAllTodos)
	// mux.HandleFunc("POST /todos", handlers.CreateTodo)
	// mux.HandleFunc("GET /todos/{id}", handlers.GetTodoByID)
	// mux.HandleFunc("PATCH /todos/{id}", handlers.UpdateTodo)
	// mux.HandleFunc("DELETE /todos/{id}", handlers.DeleteTodo)
}