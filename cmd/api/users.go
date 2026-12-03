package main

import (
	"net/http"
	"time"
	"uuid"

	"github.com/perepalacin/internal/data"
	"github.com/perepalacin/internal/ui"
	"github.com/perepalacin/internal/validator"
)

// Use this function to get the user that issued the request after going through the middleware layer
func (app *application) getContextUser(r *http.Request) (data.User, bool) {
	user, ok := r.Context().Value(userContextKey).(data.User)
	return user, ok
}

func (app *application) signUpUserHandler(w http.ResponseWriter, r *http.Request) {
	var input data.CreateUserRequest

	if err := app.readJSON(w, r, &input); err != nil {
		app.returnApiErrorRepsonse(w, r, http.StatusUnprocessableEntity, "payload could not be processed", nil)
		return
	}

	var newUser data.User = data.User{
		ID:        uuid.New(),
		Name:      input.Name,
		CreatedAt: time.Now(),
	}

	v := validator.New()
	if data.ValidateUser(v, &newUser); !v.Valid() {
		app.returnApiErrorRepsonse(w, r, http.StatusUnprocessableEntity, "payload is not properly formatted", &v.Errors)
		return
	}

	app.usersDatabase.Save(newUser.ID.String(), newUser)

	http.SetCookie(w, &http.Cookie{
		Name:     "user_id",
		Value:    newUser.ID.String(),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   60 * 60 * 24 * 7,
	})

	w.Header().Set("HX-Redirect", "/rooms")
	w.WriteHeader(http.StatusCreated)
}

func (app *application) loginPageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("HX-Redirect", "/rooms")
	w.WriteHeader(http.StatusCreated)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := ui.SignUpPage().Render(r.Context(), w); err != nil {
		app.returnApiErrorRepsonse(w, r, http.StatusInternalServerError, "failed to generate the html template", err)
	}
}

func (app *application) usersDBDump(w http.ResponseWriter, r *http.Request) {
	users, _ := app.usersDatabase.FindAll()
	headers := make(http.Header)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	app.writeJSON(w, http.StatusCreated, envelope{"users": users}, headers)

}
