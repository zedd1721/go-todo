package routes

import (
	"todo-api/internal/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	router.GET("/todos", handlers.GetAllTodos)
	router.POST("/todos", handlers.CreateTodo)

	// mux.HandleFunc("GET /todos", handlers.GetAllTodos)
	// mux.HandleFunc("POST /todos", handlers.CreateTodo)
	// mux.HandleFunc("GET /todos/{id}", handlers.GetTodoByID)
	// mux.HandleFunc("PATCH /todos/{id}", handlers.UpdateTodo)
	// mux.HandleFunc("DELETE /todos/{id}", handlers.DeleteTodo)
}