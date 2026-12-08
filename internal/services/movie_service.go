package services

import (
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
	return m.store.CreateMovieStore(movie)
}

func (m *MovieService) GetAllMoviesService() ([]models.Movie, error) {

	return m.store.GetAllMoviesStore()
}

func (m *MovieService) GetByIDService(id int64) (models.Movie, error) {

	return m.store.GetByIDStore(id)
}
