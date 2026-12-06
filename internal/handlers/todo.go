package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"todo-api/internal/models"
	"todo-api/internal/services"
)

func GetAllTodos(w http.ResponseWriter, r *http.Request){
	todos:= services.GetAllTodos()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todos)
}

func CreateTodo(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTodoRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "Invalid request Body", http.StatusBadRequest)
		return
	}

	todo, err := services.CreateTodo(req.Title)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(todo)

}

func GetTodoByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id<=0 {
		http.Error(w, "Invalid Id", http.StatusNotFound)
		return
	}

	todo, err := services.GetTodoByID(id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}

func UpdateTodo(w http.ResponseWriter, r *http.Request){
	id, err := strconv.Atoi(r.PathValue("id"))

	if err!= nil || id<=0 {
		http.Error(w, "Invalid Todo Request", http.StatusBadRequest)
		return
	}

	var req models.UpdateTodoRequest

	err = json.NewDecoder(r.Body).Decode(&req)

	if err!= nil {
		http.Error(w, "Invalid Request", http.StatusBadRequest)
		return
	}
	todo, err := services.UpdateTodo(id, req)

	if err != nil {
		if errors.Is(err, services.ErrTodoNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(todo)
}


func DeleteTodo(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil || id<=0 {
		http.Error(w, "Invalid Todo Id", http.StatusBadRequest)
		return
	}

	err = services.DeleteTodo(id)

	if err!=nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}