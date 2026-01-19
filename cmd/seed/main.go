package main

import (
	"log"
	"time"

	"github.com/google/uuid"

	"urbanreport-api/config"
	"urbanreport-api/models"
	"urbanreport-api/repositories"
	"urbanreport-api/utils"
)

func main() {
	cfg := config.Load()

	db := utils.Connect(cfg.DatabaseURL)

	// Auto migrate
	if err := db.AutoMigrate(&models.User{}); err != nil {
		log.Fatalf("migrate error: %v", err)
	}

	userRepo := repositories.NewUserRepository(db)

	// Normal user credentials
	normalUserEmail := "user@urbanreport.com"
	normalUserPassword := "user123456"
	normalUserName := "John Citizen"

	// Admin user credentials
	adminUserEmail := "admin@urbanreport.com"
	adminUserPassword := "admin123456"
	adminUserName := "Admin User"

	// Check if users already exist
	existingUser, _ := userRepo.GetByEmail(normalUserEmail)
	if existingUser != nil {
		log.Printf("Normal user already exists: %s", normalUserEmail)
	} else {
		hash, err := utils.HashPassword(normalUserPassword)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}

		normalUser := &models.User{
			ID:           uuid.New(),
			Name:         normalUserName,
			Email:        normalUserEmail,
			PasswordHash: hash,
			Role:         models.RoleCitizen,
			CreatedAt:    time.Now(),
		}

		if err := userRepo.Create(normalUser); err != nil {
			log.Fatalf("Failed to create normal user: %v", err)
		}
		log.Printf("✓ Normal user created successfully")
		log.Printf("  Email: %s", normalUserEmail)
		log.Printf("  Password: %s", normalUserPassword)
	}

	// Check if admin already exists
	existingAdmin, _ := userRepo.GetByEmail(adminUserEmail)
	if existingAdmin != nil {
		log.Printf("Admin user already exists: %s", adminUserEmail)
	} else {
		hash, err := utils.HashPassword(adminUserPassword)
		if err != nil {
			log.Fatalf("Failed to hash password: %v", err)
		}

		adminUser := &models.User{
			ID:           uuid.New(),
			Name:         adminUserName,
			Email:        adminUserEmail,
			PasswordHash: hash,
			Role:         models.RoleAdmin,
			CreatedAt:    time.Now(),
		}

		if err := userRepo.Create(adminUser); err != nil {
			log.Fatalf("Failed to create admin user: %v", err)
		}
		log.Printf("✓ Admin user created successfully")
		log.Printf("  Email: %s", adminUserEmail)
		log.Printf("  Password: %s", adminUserPassword)
	}

	log.Println("\n=== User Credentials ===")
	log.Println("\nNormal User:")
	log.Printf("  Email: %s", normalUserEmail)
	log.Printf("  Password: %s", normalUserPassword)
	log.Println("\nAdmin User:")
	log.Printf("  Email: %s", adminUserEmail)
	log.Printf("  Password: %s", adminUserPassword)
	log.Println("\n=== Seeding Complete ===")
}