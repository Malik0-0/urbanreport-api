package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"urbanreport-api/config"
	"urbanreport-api/handlers"
	"urbanreport-api/models"
	"urbanreport-api/repositories"
	"urbanreport-api/routes"
	"urbanreport-api/services"
	"urbanreport-api/utils"
)

func main() {
	cfg := config.Load()

	db := utils.Connect(cfg.DatabaseURL)

	// Auto migrate
	if err := db.AutoMigrate(&models.User{}, &models.Category{}, &models.Issue{}); err != nil {
		log.Fatalf("migrate error: %v", err)
	}

	// Repositories
	userRepo := repositories.NewUserRepository(db)
	issueRepo := repositories.NewIssueRepository(db)
	catRepo := repositories.NewCategoryRepository(db)

	// Services
	authSvc := services.NewAuthService(userRepo, cfg.JwtSecret)
	issueSvc := services.NewIssueService(issueRepo)
	catSvc := services.NewCategoryService(catRepo)

	// Handlers
	authHandler := handlers.NewAuthHandler(authSvc)
	issueHandler := handlers.NewIssueHandler(issueSvc)
	catHandler := handlers.NewCategoryHandler(catSvc)

	r := gin.Default()

	routes.Setup(r, authHandler, issueHandler, catHandler, cfg.JwtSecret)

	log.Printf("listening on :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
