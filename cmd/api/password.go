package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/onahvictor/greenlightapi/internal/data"
	"github.com/onahvictor/greenlightapi/internal/validator"
)

func (app *application) createPasswordResetTokenHandler(w http.ResponseWriter, r *http.Request) {
	var email struct {
		Address string `json:"email"`
	}

	err := readJSON(w, r, &email)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()

	if data.ValidateEmail(v, email.Address); !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.store.User.GetByEmail(email.Address)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			v.AddError("email", "no mathing email found")
			app.failedValidationResponse(w, r, v.Errors)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	if !user.Activated {
		v.AddError("email", "user account must be activated")
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	token, err := data.NewToken(int64(user.ID), 45*time.Minute, data.ScopePasswordReset)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	err = app.store.Token.Insert(token)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	app.recoverBackground(
		func() {
			data := map[string]any{
				"passwordResetToken": token.Plaintext,
			}

			err := app.mailer.Send(user.Email, "password_reset.html", data)
			if err != nil {
				app.logger.PrintError(err, nil)
			}
		},
	)

	msg := Envelope{"message": "an email will be sent to you containing reset instructions"}
	err = writeJSON(w, http.StatusAccepted, msg, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}

}

func (app *application) updateUserPassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Password       string `json:"password"`
		TokenPlaintext string `json:"token"`
	}

	err := readJSON(w, r, &input)
	if err != nil {
		app.badRequestResponse(w, r, err)
		return
	}

	v := validator.New()
	data.ValdiatePasswordPlaintext(v, input.Password)
	data.ValidateTokenPlaintext(v, input.TokenPlaintext)

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	user, err := app.store.User.GetForToken(data.ScopePasswordReset, input.TokenPlaintext)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			v.AddError("token", "invalid or expired password reset token")
			app.failedValidationResponse(w, r, v.Errors)
		default:
			app.serverErrorResponse(w, r, err)
		}
		return
	}

	err = user.Password.Set(input.Password)
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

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

	err = app.store.Token.DeleteAllForUser(data.ScopePasswordReset, int64(user.ID))
	if err != nil {
		app.serverErrorResponse(w, r, err)
		return
	}

	msg := Envelope{"message": "your password was successfully updated"}

	err = writeJSON(w, http.StatusOK, msg, nil)
	if err != nil {
		app.serverErrorResponse(w, r, err)
	}
}
