package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/onahvictor/greenlightapi/internal/data"
	"github.com/onahvictor/greenlightapi/internal/validator"
)

// signup/register account
func (app *application) registerUserHandler(w http.ResponseWriter, r *http.Request) {
	var inputData struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := readJSON(w, r, &inputData)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}
	user := &data.User{
		Name:      inputData.Name,
		Email:     inputData.Email,
		Activated: false,
	}

	err = user.Password.Set(inputData.Password)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	v := validator.New()

	if data.ValidateUser(v, user); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	err = app.store.User.Insert(user)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateEmail):
			v.AddError("email", "a user with this email address already exists")
			app.failedValidationResponse(w, r, v.Errors)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.store.Permission.AddForUser(int64(user.ID), `movies:read`)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	token, err := data.NewToken(int64(user.ID), 3*24*time.Hour, data.ScopeActivation)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.store.Token.Insert(token)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	app.recoverBackground(func() {
		data := map[string]any{
			"activationToken": token.Plaintext,
			"userID":          user.ID,
		}

		err = app.mailer.Send(user.Email, "user_welcome.html", data)
		if err != nil {
			app.logger.PrintError(err, nil)
			return
		}
	})

	err = writeJSON(w, http.StatusAccepted, Envelope{"user": user}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}

// activate account
func (app *application) activateUserHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		TokenPlaintext string `json:"token"`
	}

	err := readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()
	data.ValidateTokenPlaintext(v, input.TokenPlaintext)
	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.store.User.GetForToken(data.ScopeActivation, input.TokenPlaintext)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			v.AddError("token", "invalid or expired activation token")
			app.failedValidationResponse(w, r, v.Errors)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	user.Activated = true

	err = app.store.User.Update(user)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrEditConflict):
			app.editconflictResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = app.store.Token.DeleteAllForUser(data.ScopeActivation, int64(user.ID))
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = writeJSON(w, http.StatusOK, Envelope{"user": user}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

// login
func (app *application) createAuthenticationTokenHandler(w http.ResponseWriter, r *http.Request) {
	var inputData struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	err := readJSON(w, r, &inputData)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()
	data.ValidateEmail(v, inputData.Email)
	data.ValdiatePasswordPlaintext(v, inputData.Password)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.store.User.GetByEmail(inputData.Email)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			app.invalidCredentialsResponse(w, r)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	match, err := user.Password.Match(inputData.Password)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	if !match {
		app.invalidCredentialsResponse(w, r)
		return
	}

	token, err := data.NewToken(int64(user.ID), 24*time.Hour, data.ScopeAuthentication)
	if app.store.Token.Insert(token); err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = writeJSON(w, http.StatusCreated, Envelope{"authentication_token": token}, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) createActivationToken(w http.ResponseWriter, r *http.Request) {
	var Email struct {
		Address string `json:"email"`
	}

	err := readJSON(w, r, &Email)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()
	if data.ValidateEmail(v, Email.Address); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
	}

	user, err := app.store.User.GetByEmail(Email.Address)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			v.AddError("email", "no matching email address found")
			app.failedValidationResponse(w, r, v.Errors)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	token, err := data.NewToken(int64(user.ID), 3*24*time.Hour, data.ScopeActivation)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.store.Token.Insert(token)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	app.recoverBackground(func() {
		msg := map[string]string{
			"activationToken": token.Plaintext,
		}
		err = app.mailer.Send(user.Email, "token_activation.html", msg)
		if err != nil {
			app.logger.PrintError(err, nil)
		}
	})
	
	msg := Envelope{"message": "an email will be sent to you containing activation instructions"	}
	err = writeJSON(w, http.StatusAccepted, msg, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}
