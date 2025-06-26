package main

import (
	"encoding/json"
	"log"
	"os"

	"logmymedia/shared/clients"
	"logmymedia/shared/models"

	"github.com/joho/godotenv"
)

type SearchService struct {
	mongoClient    *clients.MongoClient
	rabbitMQClient *clients.RabbitMQClient
}

func main() {
	// Load environment variables
	godotenv.Load()

	// Initialize MongoDB client
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://admin:password123@mongodb:27017/logmymedia?authSource=admin"
	}

	mongoClient, err := clients.NewMongoClient(mongoURI, "logmymedia")
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoClient.Close()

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

	// Create search service
	searchService := &SearchService{
		mongoClient:    mongoClient,
		rabbitMQClient: rabbitMQClient,
	}

	// Declare queues
	_, err = rabbitMQClient.DeclareQueue("search_requests")
	if err != nil {
		log.Fatalf("Failed to declare search_requests queue: %v", err)
	}

	_, err = rabbitMQClient.DeclareQueue("search_responses")
	if err != nil {
		log.Fatalf("Failed to declare search_responses queue: %v", err)
	}

	log.Println("Search service started, waiting for messages...")

	// Start consuming messages
	searchService.consumeMessages()
}

func (ss *SearchService) consumeMessages() {
	msgs, err := ss.rabbitMQClient.ConsumeMessages("search_requests")
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var message models.SearchMessage
			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			log.Printf("Received search message: %+v", message)
			ss.processMessage(message)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func (ss *SearchService) processMessage(message models.SearchMessage) {
	switch message.Action {
	case "search":
		ss.searchMedia(message.Query, message.Type)
	default:
		log.Printf("Unknown action: %s", message.Action)
	}
}

func (ss *SearchService) searchMedia(query, mediaType string) {
	log.Printf("Searching for '%s' in type '%s'", query, mediaType)
	// Implementation for searching across books, series, and courses
	// This would search in MongoDB collections and return unified results
}
