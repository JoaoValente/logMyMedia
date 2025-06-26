package services

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"logmymedia/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type CourseService struct {
	collection *mongo.Collection
}

func NewCourseService(db *mongo.Database) *CourseService {
	return &CourseService{
		collection: db.Collection("courses"),
	}
}

func (s *CourseService) GetAllCourses() ([]models.Course, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := s.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var courses []models.Course
	if err = cursor.All(ctx, &courses); err != nil {
		return nil, err
	}

	return courses, nil
}

func (s *CourseService) CreateCourse(course models.Course) (*models.Course, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	course.ID = primitive.NewObjectID()
	course.CreatedAt = time.Now()
	course.UpdatedAt = time.Now()

	result, err := s.collection.InsertOne(ctx, course)
	if err != nil {
		return nil, err
	}

	course.ID = result.InsertedID.(primitive.ObjectID)
	return &course, nil
}

func (s *CourseService) UpdateCourse(id string, course models.Course) (*models.Course, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	course.UpdatedAt = time.Now()
	update := bson.M{"$set": course}

	_, err = s.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return nil, err
	}

	course.ID = objectID
	return &course, nil
}

func (s *CourseService) DeleteCourse(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	_, err = s.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	return err
}

func (s *CourseService) GetCourseDetails(title, platform string) (*models.ExternalAPIResponse, error) {
	platformLower := strings.ToLower(platform)
	
	// Route to appropriate API based on platform
	if strings.Contains(platformLower, "udemy") {
		return s.fetchFromUdemy(title, os.Getenv("UDEMY_API_KEY"))
	} else if strings.Contains(platformLower, "coursera") {
		return s.fetchFromCoursera(title, os.Getenv("COURSERA_API_KEY"))
	}

	// Fallback for other platforms
	return s.getFallbackCourseData(title, platform), nil
}

func (s *CourseService) fetchFromUdemy(title, apiKey string) (*models.ExternalAPIResponse, error) {
	if apiKey == "" {
		return s.getFallbackCourseData(title, "Udemy"), nil
	}

	// Placeholder for Udemy API integration
	client := &http.Client{Timeout: 10 * time.Second}
	
	// Example URL (adjust based on actual Udemy API)
	apiURL := fmt.Sprintf("https://www.udemy.com/api-2.0/courses/?search=%s", 
		url.QueryEscape(title))

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return s.getFallbackCourseData(title, "Udemy"), nil
	}

	// Add API key to headers (adjust based on Udemy API requirements)
	req.Header.Add("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return s.getFallbackCourseData(title, "Udemy"), nil
	}
	defer resp.Body.Close()

	// Parse response (simplified)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return s.getFallbackCourseData(title, "Udemy"), nil
	}

	// For now, return fallback data
	_ = body
	return s.getFallbackCourseData(title, "Udemy"), nil
}

func (s *CourseService) fetchFromCoursera(title, apiKey string) (*models.ExternalAPIResponse, error) {
	if apiKey == "" {
		return s.getFallbackCourseData(title, "Coursera"), nil
	}

	// Placeholder for Coursera API integration
	client := &http.Client{Timeout: 10 * time.Second}
	
	// Example URL (adjust based on actual Coursera API)
	apiURL := fmt.Sprintf("https://api.coursera.org/api/courses.v1?q=search&query=%s", 
		url.QueryEscape(title))

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return s.getFallbackCourseData(title, "Coursera"), nil
	}

	// Add API key (adjust based on Coursera API requirements)
	req.Header.Add("Authorization", "Bearer "+apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return s.getFallbackCourseData(title, "Coursera"), nil
	}
	defer resp.Body.Close()

	// Parse response (simplified)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return s.getFallbackCourseData(title, "Coursera"), nil
	}

	// For now, return fallback data
	_ = body
	return s.getFallbackCourseData(title, "Coursera"), nil
}

func (s *CourseService) getFallbackCourseData(title, platform string) *models.ExternalAPIResponse {
	return &models.ExternalAPIResponse{
		Description: fmt.Sprintf("Course '%s' on %s. A comprehensive course covering essential topics with practical exercises and real-world applications.", title, platform),
		Image:       fmt.Sprintf("https://source.unsplash.com/400x600/?education,%s", url.QueryEscape(platform)),
		Year:        2023,
		Rating:      4.3,
		Genres:      []string{"Technology", "Education"},
	}
}
