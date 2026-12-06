package routes

import (
	"net/http"
	"todo-api/internal/handlers"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", handlers.GetAllTodos)
	mux.HandleFunc("POST /todos", handlers.CreateTodo)
	mux.HandleFunc("GET /todos/{id}", handlers.GetTodoByID)
	mux.HandleFunc("PATCH /todos/{id}", handlers.UpdateTodo)
	mux.HandleFunc("DELETE /todos/{id}", handlers.DeleteTodo)
}