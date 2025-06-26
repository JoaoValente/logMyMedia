package main

import (
	"encoding/json"
	"log"
	"os"

	"logmymedia/shared/clients"
	"logmymedia/shared/models"

	"github.com/joho/godotenv"
)

type CourseService struct {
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

	// Create course service
	courseService := &CourseService{
		mongoClient:    mongoClient,
		rabbitMQClient: rabbitMQClient,
	}

	// Declare queues
	_, err = rabbitMQClient.DeclareQueue("course_requests")
	if err != nil {
		log.Fatalf("Failed to declare course_requests queue: %v", err)
	}

	_, err = rabbitMQClient.DeclareQueue("course_responses")
	if err != nil {
		log.Fatalf("Failed to declare course_responses queue: %v", err)
	}

	log.Println("Course service started, waiting for messages...")

	// Start consuming messages
	courseService.consumeMessages()
}

func (cs *CourseService) consumeMessages() {
	msgs, err := cs.rabbitMQClient.ConsumeMessages("course_requests")
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var message models.CourseMessage
			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshaling message: %v", err)
				continue
			}

			log.Printf("Received message: %+v", message)
			cs.processMessage(message)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func (cs *CourseService) processMessage(message models.CourseMessage) {
	switch message.Action {
	case "create":
		cs.createCourse(message.Course)
	case "update":
		cs.updateCourse(message.CourseID, message.Course)
	case "delete":
		cs.deleteCourse(message.CourseID)
	case "get":
		cs.getCourse(message.CourseID)
	case "list":
		cs.listCourses()
	default:
		log.Printf("Unknown action: %s", message.Action)
	}
}

func (cs *CourseService) createCourse(course *models.Course) {
	collection := cs.mongoClient.GetCollection("courses")
	result, err := collection.InsertOne(nil, course)
	if err != nil {
		log.Printf("Error creating course: %v", err)
		return
	}
	log.Printf("Course created with ID: %v", result.InsertedID)
}

func (cs *CourseService) updateCourse(courseID string, course *models.Course) {
	log.Printf("Updating course with ID: %s", courseID)
}

func (cs *CourseService) deleteCourse(courseID string) {
	log.Printf("Deleting course with ID: %s", courseID)
}

func (cs *CourseService) getCourse(courseID string) {
	log.Printf("Getting course with ID: %s", courseID)
}

func (cs *CourseService) listCourses() {
	log.Printf("Listing all courses")
}
