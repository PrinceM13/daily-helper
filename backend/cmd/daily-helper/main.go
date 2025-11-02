package main

import (
	"fmt"
	"log"
	"os"

	"github.com/PrinceM13/daily-helper/internal/adapters/handler"
	"github.com/PrinceM13/daily-helper/internal/adapters/repository"
	"github.com/PrinceM13/daily-helper/internal/application"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	_ "github.com/PrinceM13/daily-helper/internal/adapters/docs" // Swagger docs
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Daily Helper API
// @version         1.0
// @description     A task management API built with Go and Gin framework using Hexagonal Architecture
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@dailyhelper.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @schemes http https

func main() {
	server := gin.Default()

	// CORS middleware for frontend
	server.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port if not specified
	}

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	// Health check
	healthHandler := handler.NewHealthHandler("1.0.0", env)
	healthHandler.RegisterRoutes(server)

	// Task management
	taskRepo, err := repository.NewTaskRepo()
	if err != nil {
		log.Fatalf("Failed to create task repository: %v", err)
	}
	taskService := application.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)
	taskHandler.RegisterRoutes(server)

	// Swagger documentation endpoint
	server.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	fmt.Println("Server listening on :" + port)
	fmt.Println("Swagger docs available at: http://localhost:" + port + "/swagger/index.html")
	server.Run(":" + port)
}
