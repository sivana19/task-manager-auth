package main

import (
	"fmt"

	"task_manager/controllers"
	"task_manager/data"
	"task_manager/router"
)

func main() {
	userService := data.NewUserService()
	taskService := data.NewTaskService()

	ctrl := controllers.NewController(userService, taskService)
	r := router.SetupRouter(ctrl)

	fmt.Println("Server running on http://localhost:8080")
	fmt.Println("The first user to /register will automatically become admin.")
	r.Run(":8080")
}
