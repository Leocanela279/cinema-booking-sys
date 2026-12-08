package stores

import (
	"database/sql"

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
		INSERT INTO movies(name,image_url,description,duration)
		VALUES (?,?,?,?)
		`, movie.Name, movie.ImageURL, movie.Description, movie.Duration)

	if err != nil {
		return models.Movie{}, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return models.Movie{}, err
	}

	movie.ID = id
	return movie, nil
}

func (s *MovieStore) GetAllMoviesStore() ([]models.Movie, error) {
	rows, err := s.db.Query("SELECT * FROM movies")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	movies := make([]models.Movie, 0)
	for rows.Next() {
		var movie models.Movie

		if err := rows.Scan(&movie.ID, &movie.Name, &movie.ImageURL, &movie.Description, &movie.Duration); err != nil {
			return nil, err
		}

		movies = append(movies, movie)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return movies, nil

}

func (s *MovieStore) GetByIDStore(id int64) (models.Movie, error) {
	var movie models.Movie
	row := s.db.QueryRow("SELECT * FROM movies where id = ?", id)

	err := row.Scan(&movie.ID, &movie.Name, &movie.ImageURL, &movie.Description, &movie.Duration)

	if err != nil {
		return models.Movie{}, err
	}

	return movie, nil

}
