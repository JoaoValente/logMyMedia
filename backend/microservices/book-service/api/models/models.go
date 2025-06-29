package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Book represents a book entry
type Book struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Author      string             `json:"author" bson:"author"`
	ISBN        string             `json:"isbn" bson:"isbn"`
	Description string             `json:"description" bson:"description"`
	CoverImage  string             `json:"cover_image" bson:"cover_image"`
	Rating      float64            `json:"rating" bson:"rating"`
	Status      string             `json:"status" bson:"status"` // reading, completed, want-to-read
	Progress    int                `json:"progress" bson:"progress"` // pages read
	TotalPages  int                `json:"total_pages" bson:"total_pages"`
	StartDate   *time.Time         `json:"start_date" bson:"start_date"`
	EndDate     *time.Time         `json:"end_date" bson:"end_date"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

// BookMessage represents a RabbitMQ message for book operations
type BookMessage struct {
	Action string `json:"action"` // create, update, delete, get, list
	BookID string `json:"book_id,omitempty"`
	Book   *Book  `json:"book,omitempty"`
}
