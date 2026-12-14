package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"todo-api/internal/models"
	"todo-api/internal/services"

	"github.com/gin-gonic/gin"
)

func GetAllTodos(c *gin.Context){
	todos:= services.GetAllTodos()

	c.JSON(http.StatusOK, todos)
}

func CreateTodo(c *gin.Context) {
	var req models.CreateTodoRequest

	err := c.ShouldBindJSON(&req)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	todo, err := services.CreateTodo(req.Title)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, todo)

}

func GetTodoByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id<=0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	todo, err := services.GetTodoByID(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func UpdateTodo(c *gin.Context){
	id, err := strconv.Atoi(c.Param(("id")))

	if err!= nil || id<=0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	var req models.UpdateTodoRequest

	err = c.ShouldBindJSON(&req)

	if err!= nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}
	todo, err := services.UpdateTodo(id, req)

	if err != nil {
		if errors.Is(err, services.ErrTodoNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))

	if err != nil || id<=0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	err = services.DeleteTodo(id)

	if err!=nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.Status(http.StatusNoContent)
}