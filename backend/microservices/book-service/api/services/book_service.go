package services

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"logmymedia/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type BookService struct {
	collection *mongo.Collection
}

func NewBookService(db *mongo.Database) *BookService {
	return &BookService{
		collection: db.Collection("books"),
	}
}

func (s *BookService) GetAllBooks() ([]models.Book, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var books []models.Book
	if err = cursor.All(ctx, &books); err != nil {
		return nil, err
	}

	return books, nil
}

func (s *BookService) CreateBook(book models.Book) (*models.Book, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	book.ID = primitive.NewObjectID()
	book.CreatedAt = time.Now()
	book.UpdatedAt = time.Now()

	result, err := s.collection.InsertOne(ctx, book)
	if err != nil {
		return nil, err
	}

	book.ID = result.InsertedID.(primitive.ObjectID)
	return &book, nil
}

func (s *BookService) UpdateBook(id string, book models.Book) (*models.Book, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	book.UpdatedAt = time.Now()
	update := bson.M{"$set": book}

	_, err = s.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return nil, err
	}

	book.ID = objectID
	return &book, nil
}

func (s *BookService) DeleteBook(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	return err
}

func (s *BookService) GetBookDetails(title, author string) (*models.ExternalAPIResponse, error) {
	// Try to fetch from Goodreads API
	goodreadsKey := os.Getenv("GOODREADS_API_KEY")
	if goodreadsKey != "" {
		return s.fetchFromGoodreads(title, author, goodreadsKey)
	}

	// Fallback to mock data
	return &models.ExternalAPIResponse{
		Description: fmt.Sprintf("Description for '%s' by %s. This classic work explores themes of human nature and society. (Fetched from Goodreads or fallback)", title, author),
		Image:       fmt.Sprintf("https://source.unsplash.com/400x600/?book,%s", url.QueryEscape(title)),
		Year:        2020,
		Rating:      4.2,
		Genres:      []string{"Fiction", "Literature"},
	}, nil
}

func (s *BookService) fetchFromGoodreads(title, author, apiKey string) (*models.ExternalAPIResponse, error) {
	// Placeholder for Goodreads API integration
	// In real implementation, you would make HTTP requests to Goodreads API
	client := &http.Client{Timeout: 10 * time.Second}

	// Example URL (adjust based on actual Goodreads API)
	apiURL := fmt.Sprintf("https://www.goodreads.com/search.xml?key=%s&q=%s",
		apiKey, url.QueryEscape(title+" "+author))

	resp, err := client.Get(apiURL)
	if err != nil {
		// Return fallback data on error
		return s.getFallbackBookData(title, author), nil
	}
	defer resp.Body.Close()

	// Parse response (simplified - actual implementation would parse XML/JSON)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return s.getFallbackBookData(title, author), nil
	}

	// For now, return fallback data
	// In real implementation, parse the response body
	_ = body
	return s.getFallbackBookData(title, author), nil
}

func (s *BookService) getFallbackBookData(title, author string) *models.ExternalAPIResponse {
	return &models.ExternalAPIResponse{
		Description: fmt.Sprintf("Description for '%s' by %s. A compelling work of literature with deep themes and rich character development.", title, author),
		Image:       fmt.Sprintf("https://source.unsplash.com/400x600/?book,%s", url.QueryEscape(title)),
		Year:        2020,
		Rating:      4.2,
		Genres:      []string{"Fiction", "Literature"},
	}
}
