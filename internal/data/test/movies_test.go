package mock

import "github.com/onahvictor/greenlightapi/internal/data"

type MockMovieModel struct{}

func (m *MockMovieModel) Insert(movie *data.Movie) error {
	return nil
}

func (m *MockMovieModel) Get(id int64) (*data.Movie, error) {
	return nil, nil
}

func (m *MockMovieModel) Update(movie *data.Movie) error {
	return nil
}

func (m *MockMovieModel) Delete(id int64) error {
	return nil
}

func (m *MockMovieModel) GetAll(title string, genres []string, filters data.Filters) ([]*data.Movie, *data.Metadata, error) {
	return nil, nil, nil
}
