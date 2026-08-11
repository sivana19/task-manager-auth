// Package router is the "table of contents" for the whole
// API - same role main() played in your earlier projects,
// just moved into its own file. This is where you decide,
// route by route, which middleware guards it before the
// real handler runs.
package router

import (
	"github.com/gin-gonic/gin"

	"task_manager/controllers"
	"task_manager/middleware"
)

func SetupRouter(ctrl *controllers.Controller) *gin.Engine {
	r := gin.Default()

	// ---- Public routes: no token required ----
	r.POST("/register", ctrl.Register)
	r.POST("/login", ctrl.Login)

	// ---- Authenticated routes: any logged-in user ----
	// r.Group creates a "bundle" of routes that all share the
	// same middleware, instead of repeating .Use(...) on each one.
	authenticated := r.Group("/")
	authenticated.Use(middleware.AuthRequired())
	{
		authenticated.GET("/tasks", ctrl.GetTasks)
		authenticated.GET("/tasks/:id", ctrl.GetTask)
	}

	// ---- Admin-only routes: logged in AND role == "admin" ----
	// Two middlewares stack here: AuthRequired runs first (must
	// be logged in at all), then AdminRequired runs second (must
	// specifically be an admin). Order matters - AdminRequired
	// depends on AuthRequired having already set "role" on the
	// context.
	adminOnly := r.Group("/")
	adminOnly.Use(middleware.AuthRequired(), middleware.AdminRequired())
	{
		adminOnly.POST("/tasks", ctrl.CreateTask)
		adminOnly.PUT("/tasks/:id", ctrl.UpdateTask)
		adminOnly.DELETE("/tasks/:id", ctrl.DeleteTask)
		adminOnly.POST("/promote/:id", ctrl.Promote)
	}

	return r
}
