package main

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/onahvictor/greenlightapi/internal/data"
	"github.com/onahvictor/greenlightapi/internal/validator"
)

type Envelope map[string]any

func (app *application) creatMovieHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title   string       `json:"title"`
		Year    int32        `json:"year"`
		Runtime data.Runtime `json:"runtime"`
		Genres  []string     `json:"genres"`
	}

	err := readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	movie := &data.Movie{
		Title:   input.Title,
		Year:    input.Year,
		Runtime: input.Runtime,
		Genres:  input.Genres,
	}

	validate := validator.New()
	data.ValidateMovie(validate, movie)
	if !validate.Valid() {
		app.failedValidationResponse(w, r, validate.Errors)
		return
	}

	err = app.store.Movie.Insert(movie)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	headers := make(http.Header)
	headers.Set("Location", fmt.Sprintf("/v1/movies/%d", movie.ID))

	err = writeJSON(w, http.StatusCreated, Envelope{"movie": movie}, headers)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// showMovie
func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := readIDParam(r)
	if err != nil {
		app.notFound(w, r)
		return
	}

	movie, err := app.store.Movie.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFound(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = writeJSON(w, http.StatusOK, &movie, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

}

// Update
func (app *application) updateMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := readIDParam(r)
	if err != nil {
		app.notFound(w, r)
		return
	}

	movie, err := app.store.Movie.Get(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFound(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	var inputJSON struct {
		Title   *string       `json:"title"`
		Year    *int32        `json:"year"`
		Runtime *data.Runtime `json:"runtime"`
		Genres  []string      `json:"genres"`
	}

	err = readJSON(w, r, &inputJSON)
	if err != nil {
		app.badRequestResponse(w, r, err)
	}

	if inputJSON.Title != nil {
		movie.Title = *inputJSON.Title
	}
	if inputJSON.Year != nil {
		movie.Year = *inputJSON.Year
	}
	if inputJSON.Runtime != nil {
		movie.Runtime = *inputJSON.Runtime
	}
	if inputJSON.Genres != nil {
		movie.Genres = inputJSON.Genres
	}

	v := validator.New()
	if data.ValidateMovie(v, movie); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.store.Movie.Update(movie)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			app.editconflictResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = writeJSON(w, http.StatusOK, Envelope{"movie": movie}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) deleteMovieHandler(w http.ResponseWriter, r *http.Request) {
	id, err := readIDParam(r)
	if err != nil {
		app.notFound(w, r)
		return
	}

	err = app.store.Movie.Delete(id)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.notFound(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = writeJSON(w, http.StatusOK, Envelope{"message": "movie sucessfully deleted"}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) listMovieHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title  string
		Genres []string
		data.Filters
	}

	v := validator.New()
	qs := r.URL.Query()
	fmt.Printf("%#v\n", qs)

	//localhost:4000/v1/movies?title=godfather&genres=crime,drama&page=1&page_size=5&sort=-year
	input.Title = readString(qs, "title", "")
	input.Genres = readCSV(qs, "genres", []string{})
	input.Filters.Page = readInt(qs, "page", 1, v)
	input.Filters.PageSize = readInt(qs, "page_size", 20, v)
	input.Filters.Sort = readString(qs, "sort", "id")
	input.Filters.SortSafelist = []string{"id", "title", "year", "runtime", "id", "-title", "-year", "-runtime"}

	if data.ValidateFilters(&input.Filters, v); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	movies, metadata, err := app.store.Movie.GetAll(input.Title, input.Genres, input.Filters)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = writeJSON(w, http.StatusOK, Envelope{"movies": movies, "metadata": metadata}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}
