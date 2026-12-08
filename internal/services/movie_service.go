package services

import (
	"errors"

	"github.com/Leocanela279/cinema-booking-sys/internal/models"
	"github.com/Leocanela279/cinema-booking-sys/internal/stores"
)

type MovieService struct {
	store *stores.MovieStore
}

func NewMovieService(store *stores.MovieStore) *MovieService {
	return &MovieService{
		store: store,
	}
}

func (m *MovieService) CreateMovieService(movie models.Movie) (models.Movie, error) {

	if movie.Name == "" {
		return models.Movie{}, errors.New("movie name is required")
	}

	//TODO
	/*if movie.Description == "" {
	return models.Movie{}, errors.New("movie description is required")
	}*/

	if movie.Duration < 0 {
		return models.Movie{}, errors.New("duration must be a positive value")
	}

	return movie, nil
}
