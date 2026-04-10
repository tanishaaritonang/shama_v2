package controllers

import (
	"net/http"
	"strconv"

	"github.com/Massad/gin-boilerplate/forms"
	"github.com/Massad/gin-boilerplate/models"

	"github.com/gin-gonic/gin"
)

// TaskController struct
type TaskController struct{}

var taskModel = new(models.TaskModel)

// Create - create new task
// @Summary Create a new task
// @Description Create a new task for the authenticated user
// @Tags Task
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param task body forms.TaskForm true "Task data"
// @Success 201 {object} models.Task
// @Failure 400 {object} models.MessageResponse
// @Router /task [post]
func (ctrl TaskController) Create(c *gin.Context) {
	var form forms.TaskForm

	if validationErr := c.ShouldBindJSON(&form); validationErr != nil {
		message := forms.Translate(validationErr, forms.TaskMessages)
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	userID := getUserID(c)
	task, err := taskModel.Create(form, userID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, task)
}

// All - get all tasks
// @Summary Get all tasks
// @Description Get all tasks for the authenticated user
// @Tags Task
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Task
// @Failure 401 {object} models.MessageResponse
// @Router /tasks [get]
func (ctrl TaskController) All(c *gin.Context) {
	userID := getUserID(c)

	tasks, err := taskModel.All(userID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch tasks"})
		return
	}

	c.JSON(http.StatusOK, tasks)
}

// One - get single task
// @Summary Get one task
// @Description Get a single task by ID
// @Tags Task
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Success 200 {object} models.Task
// @Failure 404 {object} models.MessageResponse
// @Router /task/{id} [get]
func (ctrl TaskController) One(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid task ID"})
		return
	}

	userID := getUserID(c)

	task, err := taskModel.One(taskID, userID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// Update - update task
// @Summary Update a task
// @Description Update task title and description
// @Tags Task
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Param task body forms.TaskForm true "Task data"
// @Success 200 {object} models.Task
// @Failure 400 {object} models.MessageResponse
// @Failure 404 {object} models.MessageResponse
// @Router /task/{id} [put]
func (ctrl TaskController) Update(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid task ID"})
		return
	}

	var form forms.TaskForm
	if validationErr := c.ShouldBindJSON(&form); validationErr != nil {
		message := forms.Translate(validationErr, forms.TaskMessages)
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	userID := getUserID(c)

	task, err := taskModel.Update(taskID, userID, form)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateStatus - update task status
// @Summary Update task status
// @Description Update task status (pending, in_progress, completed, cancelled)
// @Tags Task
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Param status body forms.TaskStatusForm true "New status"
// @Success 200 {object} models.Task
// @Failure 400 {object} models.MessageResponse
// @Failure 404 {object} models.MessageResponse
// @Router /task/{id}/status [put]
func (ctrl TaskController) UpdateStatus(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid task ID"})
		return
	}

	var form forms.TaskStatusForm
	if validationErr := c.ShouldBindJSON(&form); validationErr != nil {
		message := forms.Translate(validationErr, forms.TaskMessages)
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": message})
		return
	}

	userID := getUserID(c)

	task, err := taskModel.UpdateStatus(taskID, userID, form)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, task)
}

// Delete - delete task
// @Summary Delete a task
// @Description Delete a task by ID
// @Tags Task
// @Security BearerAuth
// @Param id path int true "Task ID"
// @Success 200 {object} models.MessageResponse
// @Failure 404 {object} models.MessageResponse
// @Router /task/{id} [delete]
func (ctrl TaskController) Delete(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "Invalid task ID"})
		return
	}

	userID := getUserID(c)

	err = taskModel.Delete(taskID, userID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}
