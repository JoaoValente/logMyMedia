package main

import (
	"encoding/json"
	"log"
	"os"

	"logmymedia/shared/clients"
	"logmymedia/shared/models"

	"github.com/joho/godotenv"
)

type BookService struct {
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

	// Create book service
	bookService := &BookService{
		mongoClient:    mongoClient,
		rabbitMQClient: rabbitMQClient,
	}

	// Declare queues
	_, err = rabbitMQClient.DeclareQueue("book_requests")
	if err != nil {
		log.Fatalf("Failed to declare book_requests queue: %v", err)
	}

	_, err = rabbitMQClient.DeclareQueue("book_responses")
	if err != nil {
		log.Fatalf("Failed to declare book_responses queue: %v", err)
	}

	log.Println("Book service started, waiting for messages...")

	// Start consuming messages
	bookService.consumeMessages()
}

func (bs *BookService) consumeMessages() {
	msgs, err := bs.rabbitMQClient.ConsumeMessages("book_requests")
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var message models.BookMessage
			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			log.Printf("Received message: %+v", message)
			bs.processMessage(message)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func (bs *BookService) processMessage(message models.BookMessage) {
	switch message.Action {
	case "create":
		bs.createBook(message.Book)
	case "update":
		bs.updateBook(message.BookID, message.Book)
	case "delete":
		bs.deleteBook(message.BookID)
	case "get":
		bs.getBook(message.BookID)
	case "list":
		bs.listBooks()
	default:
		log.Printf("Unknown action: %s", message.Action)
	}
}

func (bs *BookService) createBook(book *models.Book) {
	collection := bs.mongoClient.GetCollection("books")
	result, err := collection.InsertOne(nil, book)
	if err != nil {
		log.Printf("Error creating book: %v", err)
		return
	}
	log.Printf("Book created with ID: %v", result.InsertedID)
}

func (bs *BookService) updateBook(bookID string, book *models.Book) {
	// Implementation for updating book
	log.Printf("Updating book with ID: %s", bookID)
}

func (bs *BookService) deleteBook(bookID string) {
	// Implementation for deleting book
	log.Printf("Deleting book with ID: %s", bookID)
}

func (bs *BookService) getBook(bookID string) {
	// Implementation for getting book
	log.Printf("Getting book with ID: %s", bookID)
}

func (bs *BookService) listBooks() {
	// Implementation for listing books
	log.Printf("Listing all books")
}
