package repositories

import "todo-api/internal/models"

var todos = []models.Todo{
	{ID: 1, Title: "Learn Golang", Completed: false},
	{ID: 2, Title: "Build REST API", Completed: false},
}

func GetAllTodos() []models.Todo{
	return  todos
}