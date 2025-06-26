package routes

import (
	"encoding/json"
	"net/http"

	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/gin-gonic/gin"
)

type Gateway struct {
	rabbitMQClient *RabbitMQClient
}

type RabbitMQClient struct {
	Connection *amqp.Connection
	Channel    *amqp.Channel
}

func NewGateway(rabbitMQClient *RabbitMQClient) *Gateway {
	return &Gateway{
		rabbitMQClient: rabbitMQClient,
	}
}

func (g *Gateway) SetupRoutes(router *gin.Engine) {
	api := router.Group("/api")
	{
		// Health check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "gateway"})
		})

		// Books routes
		books := api.Group("/books")
		{
			books.GET("/", g.getAllBooks)
			books.POST("/", g.createBook)
			books.GET("/details", g.getBookDetails)
			books.PUT("/:id", g.updateBook)
			books.DELETE("/:id", g.deleteBook)
		}

		// Series routes
		series := api.Group("/series")
		{
			series.GET("/", g.getAllSeries)
			series.POST("/", g.createSeries)
			series.GET("/details", g.getSeriesDetails)
			series.PUT("/:id", g.updateSeries)
			series.DELETE("/:id", g.deleteSeries)
		}

		// Courses routes
		courses := api.Group("/courses")
		{
			courses.GET("/", g.getAllCourses)
			courses.POST("/", g.createCourse)
			courses.GET("/details", g.getCourseDetails)
			courses.PUT("/:id", g.updateCourse)
			courses.DELETE("/:id", g.deleteCourse)
		}

		// Search routes
		api.GET("/search", g.searchMedia)
	}
}

// Book handlers
func (g *Gateway) getAllBooks(c *gin.Context) {
	message := map[string]interface{}{"action": "list"}
	err := g.publishMessage("book_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Request sent to book service"})
}

func (g *Gateway) createBook(c *gin.Context) {
	var book map[string]interface{}
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{"action": "create", "book": book}
	err := g.publishMessage("book_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Book creation request sent"})
}

func (g *Gateway) updateBook(c *gin.Context) {
	bookID := c.Param("id")
	var book map[string]interface{}
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{"action": "update", "book_id": bookID, "book": book}
	err := g.publishMessage("book_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Book update request sent"})
}

func (g *Gateway) deleteBook(c *gin.Context) {
	bookID := c.Param("id")
	message := map[string]interface{}{"action": "delete", "book_id": bookID}
	err := g.publishMessage("book_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Book deletion request sent"})
}

func (g *Gateway) getBookDetails(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Book details endpoint"})
}

// Series handlers
func (g *Gateway) getAllSeries(c *gin.Context) {
	message := map[string]interface{}{"action": "list"}
	err := g.publishMessage("series_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Request sent to series service"})
}

func (g *Gateway) createSeries(c *gin.Context) {
	var series map[string]interface{}
	if err := c.ShouldBindJSON(&series); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{"action": "create", "series": series}
	err := g.publishMessage("series_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Series creation request sent"})
}

func (g *Gateway) updateSeries(c *gin.Context) {
	seriesID := c.Param("id")
	var series map[string]interface{}
	if err := c.ShouldBindJSON(&series); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{"action": "update", "series_id": seriesID, "series": series}
	err := g.publishMessage("series_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Series update request sent"})
}

func (g *Gateway) deleteSeries(c *gin.Context) {
	seriesID := c.Param("id")
	message := map[string]interface{}{"action": "delete", "series_id": seriesID}
	err := g.publishMessage("series_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Series deletion request sent"})
}

func (g *Gateway) getSeriesDetails(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Series details endpoint"})
}

// Course handlers
func (g *Gateway) getAllCourses(c *gin.Context) {
	message := map[string]interface{}{"action": "list"}
	err := g.publishMessage("course_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Request sent to course service"})
}

func (g *Gateway) createCourse(c *gin.Context) {
	var course map[string]interface{}
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{"action": "create", "course": course}
	err := g.publishMessage("course_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Course creation request sent"})
}

func (g *Gateway) updateCourse(c *gin.Context) {
	courseID := c.Param("id")
	var course map[string]interface{}
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := map[string]interface{}{"action": "update", "course_id": courseID, "course": course}
	err := g.publishMessage("course_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Course update request sent"})
}

func (g *Gateway) deleteCourse(c *gin.Context) {
	courseID := c.Param("id")
	message := map[string]interface{}{"action": "delete", "course_id": courseID}
	err := g.publishMessage("course_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Course deletion request sent"})
}

func (g *Gateway) getCourseDetails(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Course details endpoint"})
}

// Search handler
func (g *Gateway) searchMedia(c *gin.Context) {
	query := c.Query("q")
	mediaType := c.Query("type")

	message := map[string]interface{}{"action": "search", "query": query, "type": mediaType}
	err := g.publishMessage("search_requests", message)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process request"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Search request sent"})
}

// Helper method to publish messages to RabbitMQ
func (g *Gateway) publishMessage(queueName string, message interface{}) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}

	return g.rabbitMQClient.Channel.Publish(
		"",        // exchange
		queueName, // routing key
		false,     // mandatory
		false,     // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
}
