package mock

import (
	"database/sql"

	"github.com/onahvictor/greenlightapi/internal/data"
)

type Store struct {
	Movie data.MovieStorer
	User  data.UserStorer
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		Movie: &data.MovieStore{DB: db},
		User:  &data.UserStore{DB: db},
	}
}

func NewMockModels() Store {
	return Store{
		Movie: &MockMovieModel{},
	}
}
