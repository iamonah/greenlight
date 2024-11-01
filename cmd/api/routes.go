package main

import (
	"expvar"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func (app *application) routes() http.Handler {
	mux := httprouter.New()
	mux.NotFound = http.HandlerFunc(app.notFound)
	mux.MethodNotAllowed = http.HandlerFunc(app.methodNotAllowed)

	mux.HandlerFunc(http.MethodGet, "/v1/healthcheck", app.healthCheckHanlder)
	//movies
	mux.HandlerFunc(http.MethodPost, "/v1/movies", app.requirePermission("movies:write", app.creatMovieHandler))
	mux.HandlerFunc(http.MethodGet, "/v1/movies/", app.requirePermission("movies:write", app.listMovieHandler))
	mux.HandlerFunc(http.MethodGet, "/v1/movies/:id", app.requirePermission("movies:read", app.showMovieHandler))
	mux.HandlerFunc(http.MethodPatch, "/v1/movies/:id", app.requirePermission("movies:write", app.updateMovieHandler))
	mux.HandlerFunc(http.MethodDelete, "/v1/movies/:id", app.requirePermission("movies:read", app.deleteMovieHandler))
	//users
	mux.HandlerFunc(http.MethodPost, "/v1/users", app.registerUserHandler)
	mux.HandlerFunc(http.MethodPut, "/v1/users/activated", app.activateUserHandler)
	mux.HandlerFunc(http.MethodPost, "/v1/tokens/authentication", app.createAuthenticationTokenHandler)
	mux.HandlerFunc(http.MethodPost, "/v1/tokens/activation", app.createActivationToken)
	//metrics
	mux.Handler(http.MethodGet, "/debug/vars", expvar.Handler())
	//password
	mux.HandlerFunc(http.MethodPost, "/v1/tokens/password-reset", app.createPasswordResetTokenHandler)
	mux.HandlerFunc(http.MethodPut, "/v1/users/password", app.updateUserPassword)

	return app.metrics(app.recoverPanic(app.enableCors(app.rateLimit(app.authenticate(mux)))))
}
