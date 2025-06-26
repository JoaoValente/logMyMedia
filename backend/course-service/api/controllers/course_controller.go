package controllers

import (
	"net/http"
	"time"

	"logmymedia/models"
	"logmymedia/services"

	"github.com/gin-gonic/gin"
)

type CourseController struct {
	service *services.CourseService
}

func NewCourseController(service *services.CourseService) *CourseController {
	return &CourseController{service: service}
}

func (ctrl *CourseController) GetAllCourses(c *gin.Context) {
	courses, err := ctrl.service.GetAllCourses()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, courses)
}

func (ctrl *CourseController) CreateCourse(c *gin.Context) {
	var course models.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse seenDate if provided
	if course.Seen && course.SeenDate == nil {
		now := time.Now()
		course.SeenDate = &now
	}

	createdCourse, err := ctrl.service.CreateCourse(course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdCourse)
}

func (ctrl *CourseController) UpdateCourse(c *gin.Context) {
	id := c.Param("id")
	
	var course models.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedCourse, err := ctrl.service.UpdateCourse(id, course)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedCourse)
}

func (ctrl *CourseController) DeleteCourse(c *gin.Context) {
	id := c.Param("id")
	
	err := ctrl.service.DeleteCourse(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
}

func (ctrl *CourseController) GetCourseDetails(c *gin.Context) {
	title := c.Query("title")
	platform := c.Query("platform")

	if title == "" || platform == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and platform are required"})
		return
	}

	details, err := ctrl.service.GetCourseDetails(title, platform)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, details)
}
