package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/mrinshad/jobtrack-backend/internal/database"
	"github.com/mrinshad/jobtrack-backend/internal/handlers"
	"github.com/mrinshad/jobtrack-backend/internal/repository"
	"github.com/mrinshad/jobtrack-backend/internal/routes"
	"github.com/mrinshad/jobtrack-backend/internal/services"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on system environment variables")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	ctx := context.Background()
	dbPool, err := database.NewConnection(ctx)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer dbPool.Close()

	// Auth
	userRepo := repository.NewUserRepository(dbPool)
	authService := services.NewAuthService(userRepo, jwtSecret)
	authHandler := handlers.NewAuthHandler(authService)

	// Dependency Injection
	companyRepo := repository.NewCompanyRepository(dbPool)
	companyService := services.NewCompanyService(companyRepo)
	companyHandler := handlers.NewCompanyHandler(companyService)

	// Roles
	roleRepo := repository.NewRoleRepository(dbPool)
	roleService := services.NewRoleService(roleRepo)
	roleHandler := handlers.NewRoleHandler(roleService)

	// Applications
	applicationRepo := repository.NewApplicationRepository(dbPool)
	applicationService := services.NewApplicationService(applicationRepo)
	applicationHandler := handlers.NewApplicationHandler(applicationService)

	// Status History
	statusHistoryRepo := repository.NewStatusHistoryRepository(dbPool)
	statusHistoryService := services.NewStatusHistoryService(statusHistoryRepo)
	statusHistoryHandler := handlers.NewStatusHistoryHandler(statusHistoryService)

	// Communications
	communicationRepo := repository.NewCommunicationRepository(dbPool)
	communicationService := services.NewCommunicationService(communicationRepo)
	communicationHandler := handlers.NewCommunicationHandler(communicationService)

	//Dashboard
	dashboardRepo := repository.NewDashboardRepository(dbPool)
	dashboardService := services.NewDashboardService(dashboardRepo)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)

	router := routes.SetupRoutes(companyHandler, roleHandler, applicationHandler,
		statusHistoryHandler, communicationHandler, dashboardHandler,
		authHandler, jwtSecret)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

