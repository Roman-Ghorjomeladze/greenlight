package main

import (
	"net/http"
	"time"

	"github.com/Roman-Ghorjomeladze/greenlight.git/internal/data"
)

func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {

	id, err := app.readIdParam(r)

	if err != nil || id < 1 {
		app.notFoundResponse(w, r)
		return
	}

	movie := data.Movie {
		ID: id,
		CreatedAt: time.Now(),
		Title: "ცისფერი მთები",
		Runtime: 105,
		Genres: []string{"drama", "romance", "war"},
		Version: 1,
	}

	err = app.writeJSON(w, http.StatusOK, envelope{"movie": movie}, nil)
	if err != nil {
		app.errorResponse(w, r, http.StatusInternalServerError, "Something went wrong")
		return
	}

}

func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	movie := data.Movie{
		ID: 1,
		CreatedAt: time.Now(),
		Title: "Some movie",
		Year: 2023,
		Runtime: 120,
		Genres: []string{"some"},
		Version: 2,
	}

	err := app.writeJSON(w, http.StatusOK, envelope{"movie": movie}, nil)

	if err != nil {
		app.logger.Error(err.Error())
		http.Error(w, "Server error", http.StatusInternalServerError)
	}
}