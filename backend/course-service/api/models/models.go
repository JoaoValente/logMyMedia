package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Course represents an online course entry
type Course struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Instructor  string             `json:"instructor" bson:"instructor"`
	Platform    string             `json:"platform" bson:"platform"` // Udemy, Coursera, etc.
	Description string             `json:"description" bson:"description"`
	ThumbnailImage string          `json:"thumbnail_image" bson:"thumbnail_image"`
	Rating      float64            `json:"rating" bson:"rating"`
	Status      string             `json:"status" bson:"status"` // enrolled, in-progress, completed
	Progress    int                `json:"progress" bson:"progress"` // percentage completed
	Duration    int                `json:"duration" bson:"duration"` // duration in minutes
	StartDate   *time.Time         `json:"start_date" bson:"start_date"`
	EndDate     *time.Time         `json:"end_date" bson:"end_date"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

// CourseMessage represents a RabbitMQ message for course operations
type CourseMessage struct {
	Action   string  `json:"action"` // create, update, delete, get, list
	CourseID string  `json:"course_id,omitempty"`
	Course   *Course `json:"course,omitempty"`
}
