package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/Leocanela279/cinema-booking-sys/internal/models"
	"github.com/Leocanela279/cinema-booking-sys/internal/services"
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

func (m *MovieHandler) CreateMovie(w http.ResponseWriter, r *http.Request) {
	var req MovieRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Add("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createdMovie)

	fmt.Println(req.Name)
}
