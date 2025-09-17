package contollers

import (
	"fmt"
	"gin/api/models"

	"github.com/gin-gonic/gin"
)


func GetTodos(c *gin.Context) {

	var todos []models.Todo
	models.DB.Find(&todos)

	c.JSON(200, gin.H{
		"data": todos,
	})

}

func CreateTodo(c *gin.Context) {
	var input models.CreateTodoInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	
	todo := models.Todo{Title: input.Title, Completed: input.Completed}
	models.DB.Create(&todo)
	c.JSON(200, gin.H{"data": todo})
}

func GetTodo(c *gin.Context) {
	var todo models.Todo
	if err := models.DB.Where("id = ?", c.Param("id")).First(&todo).Error; err != nil {
		c.JSON(400, gin.H{"error": "Record not found!"})
		return
	}
	
	c.JSON(200, gin.H{"data": todo})

}

func UpdateTodo(c *gin.Context) {
	var input models.UpdateTodoInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	fmt.Println(c.Param("id"))

	var todo models.Todo
	if err := models.DB.Where("id = ?", c.Param("id")).First(&todo).Error; err != nil {
		c.JSON(400, gin.H{"error": "Record not found!"})
		return
	}

	todo.Title = input.Title
	todo.Completed = input.Completed
	models.DB.Save(&todo)

	c.JSON(200, gin.H{"data": todo})

}

func DeleteTodo(c *gin.Context) {

	if c.Param("id") == "" {
		c.JSON(400, gin.H{"error": "ID is required!"})
		return
	}

	var todo models.Todo
	if err := models.DB.Where("id = ?", c.Param("id")).First(&todo).Error; err != nil {
		c.JSON(400, gin.H{"error": "Record not found!"})
		return
	}

	models.DB.Delete(&todo)
	c.JSON(200, gin.H{"data": true})
}