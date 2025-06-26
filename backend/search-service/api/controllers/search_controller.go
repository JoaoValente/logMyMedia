package controllers

import (
	"net/http"

	"logmymedia/services"

	"github.com/gin-gonic/gin"
)

type SearchController struct {
	service *services.SearchService
}

func NewSearchController(service *services.SearchService) *SearchController {
	return &SearchController{service: service}
}

func (ctrl *SearchController) SearchMedia(c *gin.Context) {
	query := c.Query("q")
	mediaType := c.DefaultQuery("type", "all")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter 'q' is required"})
		return
	}

	results, err := ctrl.service.SearchMedia(query, mediaType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}
