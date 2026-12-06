package services

import (
	"errors"
	"strings"
	"todo-api/internal/models"
	"todo-api/internal/repositories"
)

func GetAllTodos() []models.Todo{
	return repositories.GetAllTodos()
}

func CreateTodo(title string) (models.Todo, error) {
	title = strings.TrimSpace(title)

	if title == "" {
		return models.Todo{}, errors.New("Title is required")
	}

	return repositories.CreateTodo(title), nil
}

func GetTodoByID(id int) (models.Todo, error) {
	todo, found := repositories.GetTodoByID(id)

	if !found {
		return models.Todo{}, errors.New("Todo not found")
	}

	return todo, nil
}

var ErrTodoNotFound = errors.New("Todo not found!")

func UpdateTodo(id int, req models.UpdateTodoRequest) (models.Todo, error) {
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)

		if title == "" {
			return models.Todo{}, errors.New("Title is required")
		}
		req.Title = &title
	}

	todo, found := repositories.UpdateTodo(id, req)

	if !found {
		return models.Todo{}, ErrTodoNotFound
	}

	return todo, nil
}

func DeleteTodo(id int) error {
	deleted := repositories.DeleteTodo(id)

	if !deleted {
		return ErrTodoNotFound
	}

	return nil
}