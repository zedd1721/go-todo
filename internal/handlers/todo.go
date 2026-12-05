package handlers

import (
	"encoding/json"
	"net/http"
	"todo-api/internal/services"
)

func GetAllTodos(w http.ResponseWriter, r *http.Request){
	todos:= services.GetAllTodos()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}