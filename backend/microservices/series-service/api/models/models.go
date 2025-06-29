package models

import (
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Series represents a TV series entry
type Series struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Title       string             `json:"title" bson:"title"`
	Description string             `json:"description" bson:"description"`
	PosterImage string             `json:"poster_image" bson:"poster_image"`
	Rating      float64            `json:"rating" bson:"rating"`
	Status      string             `json:"status" bson:"status"` // watching, completed, want-to-watch
	Genre       []string           `json:"genre" bson:"genre"`
	ReleaseYear int                `json:"release_year" bson:"release_year"`
	Seasons     []Season           `json:"seasons" bson:"seasons"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

// Season represents a season of a series
type Season struct {
	Number    int       `json:"number" bson:"number"`
	Episodes  []Episode `json:"episodes" bson:"episodes"`
	Completed bool      `json:"completed" bson:"completed"`
}

// Episode represents an episode
type Episode struct {
	Number    int    `json:"number" bson:"number"`
	Title     string `json:"title" bson:"title"`
	Watched   bool   `json:"watched" bson:"watched"`
	WatchDate *time.Time `json:"watch_date" bson:"watch_date"`
}

// SeriesMessage represents a RabbitMQ message for series operations
type SeriesMessage struct {
	Action   string  `json:"action"` // create, update, delete, get, list
	SeriesID string  `json:"series_id,omitempty"`
	Series   *Series `json:"series,omitempty"`
}
