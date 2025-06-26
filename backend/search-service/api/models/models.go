package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// SearchResult represents a unified search result
type SearchResult struct {
	Type        string      `json:"type"` // "book", "series", "course"
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Image       string      `json:"image"`
	Rating      float64     `json:"rating"`
	Data        interface{} `json:"data"` // Contains the actual Book, Series, or Course object
}

// SearchMessage represents a RabbitMQ message for search operations
type SearchMessage struct {
	Action string `json:"action"` // search
	Query  string `json:"query"`
	Type   string `json:"type,omitempty"` // "book", "series", "course", "all"
}

// Generic structures for search results from different services
type BookSearchResult struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Author      string             `json:"author" bson:"author"`
	Description string             `json:"description" bson:"description"`
	CoverImage  string             `json:"cover_image" bson:"cover_image"`
	Rating      float64            `json:"rating" bson:"rating"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
}

type SeriesSearchResult struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Description string             `json:"description" bson:"description"`
	PosterImage string             `json:"poster_image" bson:"poster_image"`
	Rating      float64            `json:"rating" bson:"rating"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
}

type CourseSearchResult struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Instructor  string             `json:"instructor" bson:"instructor"`
	Platform    string             `json:"platform" bson:"platform"`
	Description string             `json:"description" bson:"description"`
	ThumbnailImage string          `json:"thumbnail_image" bson:"thumbnail_image"`
	Rating      float64            `json:"rating" bson:"rating"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
}
