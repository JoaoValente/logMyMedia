module logmymedia/book-service

go 1.21

require (
	go.mongodb.org/mongo-driver v1.13.1
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/joho/godotenv v1.5.1
	logmymedia/shared v0.0.0
)

replace logmymedia/shared => ../shared
