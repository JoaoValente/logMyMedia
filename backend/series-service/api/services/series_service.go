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

type SeriesService struct {
	collection *mongo.Collection
}

func NewSeriesService(db *mongo.Database) *SeriesService {
	return &SeriesService{
		collection: db.Collection("series"),
	}
}

func (s *SeriesService) GetAllSeries() ([]models.Series, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var series []models.Series
	if err = cursor.All(ctx, &series); err != nil {
		return nil, err
	}

	return series, nil
}

func (s *SeriesService) CreateSeries(series models.Series) (*models.Series, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	series.ID = primitive.NewObjectID()
	series.CreatedAt = time.Now()
	series.UpdatedAt = time.Now()

	result, err := s.collection.InsertOne(ctx, series)
	if err != nil {
		return nil, err
	}

	series.ID = result.InsertedID.(primitive.ObjectID)
	return &series, nil
}

func (s *SeriesService) UpdateSeries(id string, series models.Series) (*models.Series, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	series.UpdatedAt = time.Now()
	update := bson.M{"$set": series}

	_, err = s.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return nil, err
	}

	series.ID = objectID
	return &series, nil
}

func (s *SeriesService) DeleteSeries(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	return err
}

func (s *SeriesService) GetSeriesDetails(seriesName, episode string) (*models.ExternalAPIResponse, error) {
	// Try to fetch from IMDb API
	imdbKey := os.Getenv("IMDB_API_KEY")
	if imdbKey != "" {
		return s.fetchFromIMDb(seriesName, episode, imdbKey)
	}

	// Fallback to mock data
	return &models.ExternalAPIResponse{
		Description: fmt.Sprintf("Episode '%s' from %s. An engaging episode with compelling characters and storyline. (Fetched from IMDb or fallback)", episode, seriesName),
		Image:       fmt.Sprintf("https://source.unsplash.com/400x600/?tv,%s", url.QueryEscape(seriesName)),
		Year:        2022,
		Rating:      4.5,
		Genres:      []string{"Drama", "Thriller"},
	}, nil
}

func (s *SeriesService) fetchFromIMDb(seriesName, episode, apiKey string) (*models.ExternalAPIResponse, error) {
	// Placeholder for IMDb API integration
	client := &http.Client{Timeout: 10 * time.Second}
	
	// Example URL (adjust based on actual IMDb API)
	apiURL := fmt.Sprintf("https://imdb-api.com/en/API/SearchSeries/%s?expression=%s", 
		apiKey, url.QueryEscape(seriesName))

	resp, err := client.Get(apiURL)
	if err != nil {
		return s.getFallbackSeriesData(seriesName, episode), nil
	}
	defer resp.Body.Close()

	// Parse response (simplified)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return s.getFallbackSeriesData(seriesName, episode), nil
	}

	// For now, return fallback data
	_ = body
	return s.getFallbackSeriesData(seriesName, episode), nil
}

func (s *SeriesService) getFallbackSeriesData(seriesName, episode string) *models.ExternalAPIResponse {
	return &models.ExternalAPIResponse{
		Description: fmt.Sprintf("Episode '%s' from %s. A thrilling episode with excellent character development and plot progression.", episode, seriesName),
		Image:       fmt.Sprintf("https://source.unsplash.com/400x600/?tv,%s", url.QueryEscape(seriesName)),
		Year:        2022,
		Rating:      4.5,
		Genres:      []string{"Drama", "Thriller"},
	}
}
