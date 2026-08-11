// Package controllers translates HTTP requests into calls on
// the data services, and turns the results back into JSON
// responses. This is the same "handler" role your original
// Task Management API had, just now split across user auth
// AND tasks in one place.
package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"task_manager/data"
	"task_manager/middleware"
	"task_manager/models"
)

type Controller struct {
	Users *data.UserService
	Tasks *data.TaskService
}

func NewController(users *data.UserService, tasks *data.TaskService) *Controller {
	return &Controller{Users: users, Tasks: tasks}
}

// ---------------------------------------------------------
// AUTH HANDLERS
// ---------------------------------------------------------

type registerInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// POST /register
func (ctrl *Controller) Register(c *gin.Context) {
	var input registerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}

	user, err := ctrl.Users.CreateUser(input.Username, input.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// user.PasswordHash never appears here - the `json:"-"` tag
	// on the model strips it out automatically.
	c.JSON(http.StatusCreated, user)
}

type loginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// POST /login
func (ctrl *Controller) Login(c *gin.Context) {
	var input loginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "username and password are required"})
		return
	}

	user, err := ctrl.Users.GetByUsername(input.Username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	if !ctrl.Users.CheckPassword(user, input.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	token, err := middleware.GenerateToken(user.ID, user.Username, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token})
}

// POST /promote/:id - admin only (enforced by middleware in router.go)
func (ctrl *Controller) Promote(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	if err := ctrl.Users.PromoteToAdmin(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "user promoted to admin"})
}

// ---------------------------------------------------------
// TASK HANDLERS
// Same logic as your original API - the only difference is
// WHO can reach these handlers is now controlled by the
// middleware wired up in router.go, not by anything in here.
// ---------------------------------------------------------

// GET /tasks - any authenticated user
func (ctrl *Controller) GetTasks(c *gin.Context) {
	c.JSON(http.StatusOK, ctrl.Tasks.GetAll())
}

// GET /tasks/:id - any authenticated user
func (ctrl *Controller) GetTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	task, err := ctrl.Tasks.GetByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	c.JSON(http.StatusOK, task)
}

// POST /tasks - admin only
func (ctrl *Controller) CreateTask(c *gin.Context) {
	var newTask models.Task
	if err := c.ShouldBindJSON(&newTask); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}
	created := ctrl.Tasks.Create(newTask)
	c.JSON(http.StatusCreated, created)
}

// PUT /tasks/:id - admin only
func (ctrl *Controller) UpdateTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	var updated models.Task
	if err := c.ShouldBindJSON(&updated); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: " + err.Error()})
		return
	}

	result, err := ctrl.Tasks.Update(id, updated)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	c.JSON(http.StatusOK, result)
}

// DELETE /tasks/:id - admin only
func (ctrl *Controller) DeleteTask(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return
	}

	if err := ctrl.Tasks.Delete(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "task deleted"})
}
