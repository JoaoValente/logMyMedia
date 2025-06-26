package main

import (
	"encoding/json"
	"log"
	"os"

	"logmymedia/shared/clients"
	"logmymedia/shared/models"

	"github.com/joho/godotenv"
)

type SeriesService struct {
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

	// Create series service
	seriesService := &SeriesService{
		mongoClient:    mongoClient,
		rabbitMQClient: rabbitMQClient,
	}

	// Declare queues
	_, err = rabbitMQClient.DeclareQueue("series_requests")
	if err != nil {
		log.Fatalf("Failed to declare series_requests queue: %v", err)
	}

	_, err = rabbitMQClient.DeclareQueue("series_responses")
	if err != nil {
		log.Fatalf("Failed to declare series_responses queue: %v", err)
	}

	log.Println("Series service started, waiting for messages...")

	// Start consuming messages
	seriesService.consumeMessages()
}

func (ss *SeriesService) consumeMessages() {
	msgs, err := ss.rabbitMQClient.ConsumeMessages("series_requests")
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var message models.SeriesMessage
			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			log.Printf("Received message: %+v", message)
			ss.processMessage(message)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func (ss *SeriesService) processMessage(message models.SeriesMessage) {
	switch message.Action {
	case "create":
		ss.createSeries(message.Series)
	case "update":
		ss.updateSeries(message.SeriesID, message.Series)
	case "delete":
		ss.deleteSeries(message.SeriesID)
	case "get":
		ss.getSeries(message.SeriesID)
	case "list":
		ss.listSeries()
	default:
		log.Printf("Unknown action: %s", message.Action)
	}
}

func (ss *SeriesService) createSeries(series *models.Series) {
	collection := ss.mongoClient.GetCollection("series")
	result, err := collection.InsertOne(nil, series)
	if err != nil {
		log.Printf("Error creating series: %v", err)
		return
	}
	log.Printf("Series created with ID: %v", result.InsertedID)
}

func (ss *SeriesService) updateSeries(seriesID string, series *models.Series) {
	log.Printf("Updating series with ID: %s", seriesID)
}

func (ss *SeriesService) deleteSeries(seriesID string) {
	log.Printf("Deleting series with ID: %s", seriesID)
}

func (ss *SeriesService) getSeries(seriesID string) {
	log.Printf("Getting series with ID: %s", seriesID)
}

func (ss *SeriesService) listSeries() {
	log.Printf("Listing all series")
}
