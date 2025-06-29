package main

import (
	"log"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	rabbitMQURL := os.Getenv("RABBITMQ_URL")
	if rabbitMQURL == "" {
		rabbitMQURL = "amqp://guest:guest@rabbitmq:5672/"
	}

	conn, err := amqp.Dial(rabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()

	// Declare queues for each service
	queues := []string{
		"book_requests",
		"book_responses",
		"series_requests", 
		"series_responses",
		"course_requests",
		"course_responses",
		"search_requests",
		"search_responses",
	}

	for _, queueName := range queues {
		_, err := ch.QueueDeclare(
			queueName, // name
			true,      // durable
			false,     // delete when unused
			false,     // exclusive
			false,     // no-wait
			nil,       // arguments
		)
		if err != nil {
			log.Fatalf("Failed to declare queue %s: %v", queueName, err)
		}
		log.Printf("Queue %s declared successfully", queueName)
	}

	log.Println("RabbitMQ setup completed successfully")
	log.Println("Keeping the service running...")
	
	// Keep the program running
	select {}
}
