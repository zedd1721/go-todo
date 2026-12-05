package routes

import (
	"net/http"
	"todo-api/internal/handlers"
)

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", handlers.GetAllTodos)
}