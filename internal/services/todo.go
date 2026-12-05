package services

import (
	"todo-api/internal/models"
	"todo-api/internal/repositories"
)

func GetAllTodos() []models.Todo{
	return repositories.GetAllTodos()
}
