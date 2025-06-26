package services

import (
	"context"
	"time"

	"logmymedia/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type SearchService struct {
	db *mongo.Database
}

func NewSearchService(db *mongo.Database) *SearchService {
	return &SearchService{
		db: db,
	}
}

func (s *SearchService) SearchMedia(query string, mediaType string) ([]models.SearchResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var results []models.SearchResult

	// Search in books
	if mediaType == "all" || mediaType == "book" {
		bookResults, err := s.searchBooks(ctx, query)
		if err == nil {
			results = append(results, bookResults...)
		}
	}

	// Search in series
	if mediaType == "all" || mediaType == "series" {
		seriesResults, err := s.searchSeries(ctx, query)
		if err == nil {
			results = append(results, seriesResults...)
		}
	}

	// Search in courses
	if mediaType == "all" || mediaType == "course" {
		courseResults, err := s.searchCourses(ctx, query)
		if err == nil {
			results = append(results, courseResults...)
		}
	}

	return results, nil
}

func (s *SearchService) searchBooks(ctx context.Context, query string) ([]models.SearchResult, error) {
	collection := s.db.Collection("books")
	
	// Create text search filter
	filter := bson.M{
		"$or": []bson.M{
			{"title": bson.M{"$regex": query, "$options": "i"}},
			{"author": bson.M{"$regex": query, "$options": "i"}},
			{"description": bson.M{"$regex": query, "$options": "i"}},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var books []models.Book
	if err = cursor.All(ctx, &books); err != nil {
		return nil, err
	}

	var results []models.SearchResult
	for _, book := range books {
		results = append(results, models.SearchResult{
			ID:          book.ID.Hex(),
			Title:       book.Title,
			Type:        "book",
			Author:      book.Author,
			Description: book.Description,
			Image:       book.Image,
			Rating:      book.Rating,
			Year:        book.Year,
			Genres:      book.Genres,
		})
	}

	return results, nil
}

func (s *SearchService) searchSeries(ctx context.Context, query string) ([]models.SearchResult, error) {
	collection := s.db.Collection("series")
	
	filter := bson.M{
		"$or": []bson.M{
			{"title": bson.M{"$regex": query, "$options": "i"}},
			{"series": bson.M{"$regex": query, "$options": "i"}},
			{"description": bson.M{"$regex": query, "$options": "i"}},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var series []models.Series
	if err = cursor.All(ctx, &series); err != nil {
		return nil, err
	}

	var results []models.SearchResult
	for _, s := range series {
		results = append(results, models.SearchResult{
			ID:          s.ID.Hex(),
			Title:       s.Title,
			Type:        "series",
			SeriesName:  s.SeriesName,
			Description: s.Description,
			Image:       s.Image,
			Rating:      s.Rating,
			Year:        s.Year,
			Genres:      s.Genres,
		})
	}

	return results, nil
}

func (s *SearchService) searchCourses(ctx context.Context, query string) ([]models.SearchResult, error) {
	collection := s.db.Collection("courses")
	
	filter := bson.M{
		"$or": []bson.M{
			{"title": bson.M{"$regex": query, "$options": "i"}},
			{"platform": bson.M{"$regex": query, "$options": "i"}},
			{"description": bson.M{"$regex": query, "$options": "i"}},
		},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var courses []models.Course
	if err = cursor.All(ctx, &courses); err != nil {
		return nil, err
	}

	var results []models.SearchResult
	for _, course := range courses {
		results = append(results, models.SearchResult{
			ID:          course.ID.Hex(),
			Title:       course.Title,
			Type:        "course",
			Platform:    course.Platform,
			Description: course.Description,
			Image:       course.Image,
			Rating:      course.Rating,
			Year:        course.Year,
			Genres:      course.Genres,
		})
	}

	return results, nil
}
