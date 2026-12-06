package repositories

import "todo-api/internal/models"

var todos = []models.Todo{
	{ID: 1, Title: "Learn Golang", Completed: false},
	{ID: 2, Title: "Build REST API", Completed: false},
}

var nextID = 3

func GetAllTodos() []models.Todo {
	return todos
}

func CreateTodo(title string) models.Todo {
	todo := models.Todo{
		ID:        nextID,
		Title:     title,
		Completed: false,
	}

	nextID++

	todos = append(todos, todo)

	return todo
}

func GetTodoByID(id int) (models.Todo, bool) {
	for _, todo := range todos {
		if todo.ID == id {
			return todo, true
		}
	}

	return models.Todo{}, false
}

func UpdateTodo(id int, req models.UpdateTodoRequest) (models.Todo, bool) {
	for i := range todos {
		if todos[i].ID == id {
			if req.Title != nil {
				todos[i].Title = *req.Title
			}

			if req.Completed != nil {
				todos[i].Completed = * req.Completed
			}

			return todos[i], true
		}
	}
	return models.Todo{}, false
}

func DeleteTodo(id int) bool {
	for i, todo := range todos {
		if todo.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			return true
		}
	}
	return false
}