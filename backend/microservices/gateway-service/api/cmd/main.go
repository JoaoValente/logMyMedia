package main

import (
	"log"
	"net/http"
	"os"

	"shared/clients"
	"backend/gateway-service/api/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	godotenv.Load()

	// Initialize RabbitMQ client
	rabbitMQURL := os.Getenv("RABBITMQ_URL")
	if rabbitMQURL == "" {
		rabbitMQURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	rabbitMQClient, err := clients.NewRabbitMQClient(rabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitMQClient.Close()

	// Create RabbitMQ client wrapper for routes
	routesRMQClient := &routes.RabbitMQClient{
		Connection: rabbitMQClient.Connection,
		Channel:    rabbitMQClient.Channel,
	}

	// Create gateway instance
	gateway := routes.NewGateway(routesRMQClient)

	// Setup Gin router
	r := gin.Default()

	// Setup routes
	gateway.SetupRoutes(r)

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// Start server
	log.Printf("Gateway service starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}