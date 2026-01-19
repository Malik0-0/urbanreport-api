package routes

import (
	"github.com/gin-gonic/gin"

	"urbanreport-api/handlers"
	"urbanreport-api/middlewares"
)

func Setup(r *gin.Engine, authHandler *handlers.AuthHandler, issueHandler *handlers.IssueHandler, catHandler *handlers.CategoryHandler, jwtSecret string) {
	r.Static("/uploads", "uploads")

	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	api := r.Group("")
	api.Use(middlewares.JWTAuth(jwtSecret))
	{
		api.POST("/issues", issueHandler.Create)
		api.GET("/issues/me", issueHandler.GetMine)
		api.GET("/issues/:id", issueHandler.GetByID)
		api.GET("/categories", catHandler.List)
		// admin-only
		apiAdmin := api.Group("")
		apiAdmin.Use(middlewares.RequireRole("admin"))
		apiAdmin.GET("/issues", issueHandler.GetAll)
		apiAdmin.PUT("/issues/:id/status", issueHandler.UpdateStatus)
	}
}
