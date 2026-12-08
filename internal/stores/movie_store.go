package stores

import (
	"database/sql"
	"errors"

	"github.com/Leocanela279/cinema-booking-sys/internal/models"
)

type MovieStore struct {
	db *sql.DB
}

func NewMovieStore(db *sql.DB) *MovieStore {
	return &MovieStore{
		db: db,
	}
}

func (s *MovieStore) CreateMovieStore(movie models.Movie) (models.Movie, error) {

	result, err := s.db.Exec(`
		INSERT INTO movies(name,duration)
		VALUES (?,?)
		`, movie.Name, movie.Duration)

	if err != nil {
		return models.Movie{}, errors.New("error creating movie")
	}

	id, err := result.LastInsertId()

	if err != nil {
		return models.Movie{}, errors.New("no movie found")
	}

	movie.ID = id
	return movie, nil
}
