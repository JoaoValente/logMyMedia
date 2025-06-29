package controllers

import (
	"net/http"
	"time"

	"logmymedia/models"
	"logmymedia/services"

	"github.com/gin-gonic/gin"
)

type SeriesController struct {
	service *services.SeriesService
}

func NewSeriesController(service *services.SeriesService) *SeriesController {
	return &SeriesController{service: service}
}

func (ctrl *SeriesController) GetAllSeries(c *gin.Context) {
	series, err := ctrl.service.GetAllSeries()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, series)
}

func (ctrl *SeriesController) CreateSeries(c *gin.Context) {
	var series models.Series
	if err := c.ShouldBindJSON(&series); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Parse seenDate if provided
	if series.Seen && series.SeenDate == nil {
		now := time.Now()
		series.SeenDate = &now
	}

	createdSeries, err := ctrl.service.CreateSeries(series)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, createdSeries)
}

func (ctrl *SeriesController) UpdateSeries(c *gin.Context) {
	id := c.Param("id")
	
	var series models.Series
	if err := c.ShouldBindJSON(&series); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updatedSeries, err := ctrl.service.UpdateSeries(id, series)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, updatedSeries)
}

func (ctrl *SeriesController) DeleteSeries(c *gin.Context) {
	id := c.Param("id")
	
	err := ctrl.service.DeleteSeries(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Series deleted successfully"})
}

func (ctrl *SeriesController) GetSeriesDetails(c *gin.Context) {
	series := c.Query("series")
	episode := c.Query("episode")

	if series == "" || episode == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "series and episode are required"})
		return
	}

	details, err := ctrl.service.GetSeriesDetails(series, episode)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, details)
}
