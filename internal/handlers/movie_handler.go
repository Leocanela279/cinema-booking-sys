package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Leocanela279/cinema-booking-sys/internal/models"
	"github.com/Leocanela279/cinema-booking-sys/internal/services"
	"github.com/gin-gonic/gin"
)

type MovieHandler struct {
	service *services.MovieService
}

func NewMovieHandler(service *services.MovieService) *MovieHandler {
	return &MovieHandler{
		service: service,
	}
}

type MovieRequest struct {
	Name        string `json:"name"`
	ImageURL    string `json:"image_url"`
	Description string `json:"description"`
	Duration    int    `json:"duration"`
}

type MovieResponse struct {
	Movie map[string]models.Movie
}

func (m *MovieHandler) CreateMovie(c *gin.Context) {
	var req MovieRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	movie := models.Movie{
		Name:        req.Name,
		ImageURL:    req.ImageURL,
		Description: req.Description,
		Duration:    req.Duration,
	}

	createdMovie, err := m.service.CreateMovieService(movie)

	if err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	c.JSON(http.StatusCreated, createdMovie)

	fmt.Println(req.Name)
}

func (m *MovieHandler) GetAllMovies(c *gin.Context) {

	movies, err := m.service.GetAllMoviesService()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve movies",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"movies": movies,
	})
}
func (m *MovieHandler) GetByID(c *gin.Context) {

	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error:": "invalid movie id",
		})
		return
	}

	movie, err := m.service.GetByIDService(id)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "movie not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"movie": movie,
	})

}
